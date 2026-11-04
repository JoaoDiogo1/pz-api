-- PZ API Ponte: o carteiro. Roda no servidor, recebe o que o repórter de cada
-- jogador manda, confere e grava em Zomboid/Lua/:
--   pzapi_eventos.log : uma linha JSON por acontecimento (mortes, curativos...)
--   pzapi_fotos.json  : a ficha mais recente de cada jogador
-- A pz-api lê esses dois arquivos e devolve pzapi_painel.txt (tag de cada
-- jogador e medalhas novas), que o carteiro espalha para os jogos. O perigo
-- da vida atual (NPCs e jogadores mortos) também é contado aqui.

if isClient() then
    return -- no jogo de cada jogador quem trabalha é o repórter
end

require "PzApiPonte/Comum"
local P = PzApiPonte
local DIAG = P.ARQ_DIAG_SERVIDOR

local C = {}
P.Carteiro = C

local fotos = {}
local fotosMudaram = false
local ultimaGravacaoFotos = 0
local enviadosNoMinuto = {}
local minutoAtual = 0
local recebidos = { foto = 0, evento = 0, oi = 0, descartados = 0, avisos = 0, tags = 0 }
local ultimaEntrada = {}

local TIPOS_DE_EVENTO = {
    morte = true,
    acerto_jogador = true,
    morreu = true,
    tratou = true,
    conserto = true,
    carro_destruido = true,
    isca = true,
}

-- ---------------------------------------------------------------- limpeza do que chega
-- O que chega vem do jogo do jogador: só passam chaves simples, textos curtos e
-- números dentro de limites. O nome do jogador vem sempre do servidor.
local function limpar(valor, nivel)
    nivel = nivel or 0
    local tipo = type(valor)
    if tipo == "boolean" then
        return valor
    elseif tipo == "number" then
        if valor ~= valor then
            return 0
        end
        return math.max(-10000000, math.min(10000000, valor))
    elseif tipo == "string" then
        return P.texto(valor, 80)
    elseif tipo == "table" and nivel < 4 then
        local saida, n = {}, 0
        for k, v in pairs(valor) do
            n = n + 1
            if n > 250 then
                break
            end
            local chave = k
            if type(k) == "string" then
                chave = string.sub(string.gsub(k, "[^%w_%.%-]", ""), 1, 50)
            elseif type(k) ~= "number" then
                chave = nil
            end
            if chave ~= nil and chave ~= "" then
                saida[chave] = limpar(v, nivel + 1)
            end
        end
        return saida
    end
    return nil
end

local function nomeDe(jogador)
    return P.texto(P.seguro("", function() return jogador:getUsername() end), 40)
end

local function dentroDoLimite(nome)
    local minuto = math.floor(P.agoraMs() / 60000)
    if minuto ~= minutoAtual then
        minutoAtual = minuto
        enviadosNoMinuto = {}
    end
    local n = (enviadosNoMinuto[nome] or 0) + 1
    enviadosNoMinuto[nome] = n
    return n <= P.MAX_EVENTOS_POR_MINUTO
end

-- ---------------------------------------------------------------- tag acima do nome
local function dadosGuardados()
    local md = ModData.getOrCreate("PzApiPonte")
    md.perigo = md.perigo or {}
    return md
end

-- A tag que cada jogo desenha (vitrine) junta duas coisas: a tag escolhida
-- no painel (pzapi_painel.txt) e o perigo da vida atual, contado aqui.
local tagsDoPainel = {} -- nome em minúsculas -> { t, r, g, b }
local assinaturaTags = ""
local tagsMudaram = true

local function montarTags()
    local lista = {}
    for nome, t in pairs(tagsDoPainel) do
        lista[nome] = { t = t.t, r = t.r, g = t.g, b = t.b, i = t.i }
    end
    for nome, perigo in pairs(dadosGuardados().perigo) do
        local tp = P.tagDoPerigo(perigo)
        if tp then
            local k = string.lower(tostring(nome))
            lista[k] = lista[k] or {}
            lista[k].p, lista[k].pr, lista[k].pg, lista[k].pb = tp.texto, tp.r, tp.g, tp.b
        end
    end
    return lista
end

-- Resposta do "oi": confirma a chegada (o repórter para de repetir) e já
-- manda as tags de todo mundo para quem entrou.
local function responderOi(jogador, nome)
    local perigo = dadosGuardados().perigo[nome] or 0
    sendServerCommand(jogador, P.MODULO, "tag", { oi = true, perigo = perigo })
    sendServerCommand(jogador, P.MODULO, "tags", { lista = montarTags() })
end

local function espalharTags(forcar)
    local lista = montarTags()
    local assinatura = P.json(lista)
    if not forcar and assinatura == assinaturaTags then
        return
    end
    assinaturaTags = assinatura
    recebidos.tags = recebidos.tags + 1
    sendServerCommand(P.MODULO, "tags", { lista = lista })
end

local function mudarPerigo(jogador, nome, quanto, zerar)
    local md = dadosGuardados()
    local antes = P.tagDoPerigo(md.perigo[nome] or 0)
    if zerar then
        md.perigo[nome] = 0
    else
        md.perigo[nome] = (md.perigo[nome] or 0) + quanto
    end
    if antes ~= P.tagDoPerigo(md.perigo[nome]) then
        tagsMudaram = true
    end
end

-- ---------------------------------------------------------------- recado da pz-api
local function jogadoresOnline()
    local online = {}
    local lista = P.seguro(nil, function() return getOnlinePlayers() end)
    if not lista then
        return online
    end
    for i = 0, P.seguro(0, function() return lista:size() end) - 1 do
        local j = lista:get(i)
        local nome = j and nomeDe(j) or ""
        if nome ~= "" then
            online[string.lower(nome)] = j
        end
    end
    return online
end

local function numero(v, padrao)
    local n = tonumber(v)
    if n == nil or n ~= n then
        return padrao
    end
    return math.max(0, math.min(1, n))
end

-- lerPainel lê pzapi_painel.txt (não existe = API ainda não gravou: sem tags).
local function lerPainel()
    local leitor = P.seguro(nil, function() return getFileReader(P.ARQ_PAINEL, false) end)
    if not leitor then
        return nil, nil
    end
    local tags, avisos = {}, {}
    local n = 0
    while n < 1000 do
        local ok, linha = pcall(function() return leitor:readLine() end)
        if not ok or linha == nil then
            break
        end
        n = n + 1
        local c = P.separar(linha)
        if c[1] == "T" and #c >= 6 and c[2] ~= "" then
            tags[string.lower(c[2])] = { t = P.texto(c[3], 32), r = numero(c[4], 1), g = numero(c[5], 1), b = numero(c[6], 1), i = P.icone(c[7]) }
        elseif c[1] == "A" and #c >= 8 and c[2] ~= "" then
            avisos[#avisos + 1] = { id = P.texto(c[2], 24), jogador = P.texto(c[3], 40), texto = P.texto(c[4], 32),
                r = numero(c[5], 1), g = numero(c[6], 1), b = numero(c[7], 1), chat = c[8] == "1",
                i = P.icone(c[9]), rotulo = P.texto(c[10], 20), forca = math.max(1, math.min(4, tonumber(c[11]) or 1)),
                pontos = math.max(0, math.min(100000, math.floor(tonumber(c[12]) or 0))) }
        end
    end
    pcall(function() leitor:close() end)
    return tags, avisos
end

-- Cada aviso (medalha nova) é anunciado uma vez só, e só com o jogador
-- online; quem estava fora não recebe. Na primeira leitura depois de
-- instalar só aprende os que já estavam no arquivo.
local TRES_DIAS_MS = 3 * 24 * 60 * 60 * 1000
local function anunciar(avisos)
    local md = dadosGuardados()
    md.avisados = md.avisados or {}
    local agora = P.agoraMs()
    if not md.avisosIniciados then
        for _, a in ipairs(avisos) do
            md.avisados[a.id] = agora
        end
        md.avisosIniciados = true
        return
    end
    local online = nil
    for _, a in ipairs(avisos) do
        if not md.avisados[a.id] then
            online = online or jogadoresOnline()
            if online[string.lower(a.jogador)] then
                md.avisados[a.id] = agora
                recebidos.avisos = recebidos.avisos + 1
                sendServerCommand(P.MODULO, "aviso", { jogador = a.jogador, texto = a.texto, r = a.r, g = a.g, b = a.b, chat = a.chat,
                    i = a.i, rotulo = a.rotulo, forca = a.forca, pontos = a.pontos })
                P.diag(DIAG, "aviso-" .. a.id, a.jogador .. ": " .. a.texto, 1)
            end
        end
    end
    for id, quando in pairs(md.avisados) do
        if type(quando) ~= "number" or agora - quando > TRES_DIAS_MS then
            md.avisados[id] = nil
        end
    end
end

local ultimaLeituraPainel = 0
local painelVisto = false
local function lerRecadoDaAPI(agora)
    ultimaLeituraPainel = agora
    local tags, avisos = lerPainel()
    if not tags then
        return
    end
    if not painelVisto then
        painelVisto = true
        P.diag(DIAG, "painel", "pzapi_painel.txt encontrado", 1)
    end
    tagsDoPainel = tags
    tagsMudaram = true
    anunciar(avisos)
end

-- ---------------------------------------------------------------- gravação
local function gravarEvento(nome, dados)
    dados.t = P.agoraMs()
    dados.jogador = nome
    local ok, err = P.anexar(P.ARQ_EVENTOS, P.json(dados))
    if not ok then
        P.diag(DIAG, "gravar-evento", err, 3)
    end
end

local function gravarFotos(agora)
    ultimaGravacaoFotos = agora
    if not fotosMudaram then
        return
    end
    fotosMudaram = false
    local ok, err = P.regravar(P.ARQ_FOTOS, P.json({ atualizado = agora, versao = P.VERSAO, jogadores = fotos }))
    if not ok then
        P.diag(DIAG, "gravar-fotos", err, 3)
    end
end

-- ---------------------------------------------------------------- comandos dos jogadores
local function aoComando(modulo, comando, jogador, args)
    if modulo ~= P.MODULO or not jogador then
        return
    end
    local nome = nomeDe(jogador)
    if nome == "" then
        return
    end
    if not dentroDoLimite(nome) then
        recebidos.descartados = recebidos.descartados + 1
        P.diag(DIAG, "limite-" .. nome, "passou do limite de eventos por minuto", 2)
        return
    end
    args = limpar(args or {}) or {}

    if comando == "foto" then
        recebidos.foto = recebidos.foto + 1
        args.recebida_em = P.agoraMs()
        fotos[nome] = args
        fotosMudaram = true
    elseif comando == "evento" then
        local tipo = args.tipo
        if not TIPOS_DE_EVENTO[tipo] then
            recebidos.descartados = recebidos.descartados + 1
            return
        end
        recebidos.evento = recebidos.evento + 1
        gravarEvento(nome, args)
        -- NPC conta pelo servidor (morte_srv); aqui só jogador e a própria morte.
        if tipo == "morte" and args.alvo == "jogador" then
            mudarPerigo(jogador, nome, 3)
        elseif tipo == "morreu" then
            mudarPerigo(jogador, nome, 0, true)
        end
    elseif comando == "oi" then
        recebidos.oi = recebidos.oi + 1
        local agora = P.agoraMs()
        if not ultimaEntrada[nome] or agora - ultimaEntrada[nome] > 300000 then
            ultimaEntrada[nome] = agora
            gravarEvento(nome, { tipo = "entrou", versao = P.texto(args.versao, 20) })
        end
        responderOi(jogador, nome)
    end
end

-- ---------------------------------------------------------------- mortes vistas pelo servidor
-- O servidor também sabe quem matou cada zumbi (testado na 42.21). Essa é a
-- contagem oficial: não depende do jogo do jogador nem do contador do jogo
-- (que no multiplayer conta a mais). O repórter manda só os detalhes.
local zumbisVistos = 0
local npcsVistos = 0
local function aoMorrerZumbiNoServidor(zumbi)
    zumbisVistos = zumbisVistos + 1
    local matador = P.seguro(nil, function() return zumbi:getAttackedBy() end)
    local md = P.seguro({}, function() return zumbi:getModData() end)
    local npc = md.ProjectALifeOwned == true
    -- Herói: o NPC morto estava mirando outro jogador (um amigo).
    local alvoDoNpc = npc and P.metodo(nil, zumbi, "getTarget") or nil
    local salvou = nil
    if alvoDoNpc and alvoDoNpc ~= matador and P.seguro(false, function() return instanceof(alvoDoNpc, "IsoPlayer") end) then
        salvou = P.texto(P.metodo("", alvoDoNpc, "getUsername"), 40)
        if salvou == "" then
            salvou = nil
        end
    end
    if zumbisVistos <= 15 or (npc and npcsVistos < 15) then
        if npc then
            npcsVistos = npcsVistos + 1
        end
        P.diag(DIAG, "zumbi-servidor-" .. zumbisVistos, P.json({
            matador = P.texto(matador, 60),
            modData = P.chavesDe(md, 40),
            roupa = P.metodo("?", zumbi, "getOutfitName"),
            npcALife = npc,
            alvo = P.texto(alvoDoNpc, 60),
        }), 1)
    end
    if not matador or not P.seguro(false, function() return instanceof(matador, "IsoPlayer") end) then
        return
    end
    local nome = P.texto(P.metodo("", matador, "getUsername"), 40)
    if nome == "" then
        return
    end
    local arma = P.metodo(nil, matador, "getPrimaryHandItem")
    local andar = P.metodo("", zumbi, "getVariableString", "zombieWalkType")
    gravarEvento(nome, {
        tipo = "morte_srv",
        alvo = npc and "npc" or "zumbi",
        corredor = string.find(string.lower(tostring(andar)), "sprint", 1, true) ~= nil,
        fogo = arma ~= nil and P.metodo(false, arma, "isRanged"),
        furtivo = P.metodo(false, matador, "isSneaking"),
        carro = P.metodo(nil, matador, "getVehicle") ~= nil,
        salvou = salvou,
        x = math.floor(P.metodo(0, zumbi, "getX")),
        y = math.floor(P.metodo(0, zumbi, "getY")),
    })
    if npc then
        mudarPerigo(matador, nome, 1)
    end
end

local ultimoResumo = 0
local function aoTique()
    local agora = P.agoraMs()
    if agora - ultimaGravacaoFotos >= 30000 then
        gravarFotos(agora)
    end
    if agora - ultimaLeituraPainel >= 30000 then
        local ok, err = pcall(lerRecadoDaAPI, agora)
        if not ok then
            P.diag(DIAG, "erro-painel", err, 5)
        end
    end
    if tagsMudaram then
        tagsMudaram = false
        espalharTags(false)
    end
    if P.DIAGNOSTICO and agora - ultimoResumo >= 300000 then
        ultimoResumo = agora
        P.diag(DIAG, "resumo", P.json(recebidos), 100)
    end
end

local function aoIniciarServidor()
    P.diag(DIAG, "inicio", P.json({
        versao = P.VERSAO,
        isServer = isServer(),
        isClient = isClient(),
        teste = P.TESTE,
        perigo = P.chavesDe(dadosGuardados().perigo, 40),
    }), 1)
end

Events.OnClientCommand.Add(function(m, c, j, a)
    local ok, err = pcall(aoComando, m, c, j, a)
    if not ok then
        P.diag(DIAG, "erro-comando", err, 5)
    end
end)
Events.OnZombieDead.Add(function(z) pcall(aoMorrerZumbiNoServidor, z) end)
Events.OnTick.Add(function() pcall(aoTique) end)
Events.EveryOneMinute.Add(function() pcall(aoTique) end)
if Events.OnServerStarted then
    Events.OnServerStarted.Add(function() pcall(aoIniciarServidor) end)
end
Events.OnGameStart.Add(function() pcall(aoIniciarServidor) end)

return C

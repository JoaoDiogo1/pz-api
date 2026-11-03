-- PZ API Ponte: o carteiro. Roda no servidor, recebe o que o repórter de cada
-- jogador manda, confere e grava em Zomboid/Lua/:
--   pzapi_eventos.log : uma linha JSON por acontecimento (mortes, curativos...)
--   pzapi_fotos.json  : a ficha mais recente de cada jogador
-- A pz-api lê esses dois arquivos. Também calcula a tag acima do nome.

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
local recebidos = { foto = 0, evento = 0, oi = 0, descartados = 0 }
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

local function tagDe(nome)
    local perigo = dadosGuardados().perigo[nome] or 0
    local t = P.tagDoPerigo(perigo)
    if t then
        return { texto = t.texto, r = t.r, g = t.g, b = t.b, perigo = perigo }
    end
    return { texto = "", perigo = perigo }
end

local function enviarTag(jogador, nome, respostaDoOi)
    local tag = tagDe(nome)
    tag.oi = respostaDoOi == true
    pcall(function()
        if tag.texto ~= "" then
            jogador:setTagPrefix(tag.texto)
            jogador:setTagColor(ColorInfo.new(tag.r, tag.g, tag.b, 1))
            jogador:setShowTag(true)
        else
            jogador:setTagPrefix("")
            jogador:setShowTag(false)
        end
    end)
    sendServerCommand(jogador, P.MODULO, "tag", tag)
end

local function mudarPerigo(jogador, nome, quanto, zerar)
    local md = dadosGuardados()
    local antes = P.tagDoPerigo(md.perigo[nome] or 0)
    if zerar then
        md.perigo[nome] = 0
    else
        md.perigo[nome] = (md.perigo[nome] or 0) + quanto
    end
    local depois = P.tagDoPerigo(md.perigo[nome])
    if antes ~= depois then
        enviarTag(jogador, nome)
    end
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
        enviarTag(jogador, nome, true)
    end
end

-- ---------------------------------------------------------------- mortes vistas pelo servidor
-- O servidor também sabe quem matou cada zumbi (testado na 42.21). Essa é a
-- contagem oficial: não depende do jogo do jogador nem do contador do jogo
-- (que no multiplayer conta a mais). O repórter manda só os detalhes.
local zumbisVistos = 0
local function aoMorrerZumbiNoServidor(zumbi)
    zumbisVistos = zumbisVistos + 1
    local matador = P.seguro(nil, function() return zumbi:getAttackedBy() end)
    local md = P.seguro({}, function() return zumbi:getModData() end)
    local npc = md.ProjectALifeOwned == true
    if zumbisVistos <= 15 then
        P.diag(DIAG, "zumbi-servidor-" .. zumbisVistos, P.json({
            matador = P.texto(matador, 60),
            modData = P.chavesDe(md, 40),
            roupa = P.metodo("?", zumbi, "getOutfitName"),
            npcALife = npc,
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

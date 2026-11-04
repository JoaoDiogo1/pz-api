-- PZ API Ponte: a vitrine. Roda no jogo de cada jogador e desenha, em cima
-- dos personagens que estão perto:
--   a tag   : a escolhida no painel (cor do painel) e o perigo da vida atual
--             entre colchetes ([Perigoso], [Letal], [Ceifador]);
--   o aviso : quando alguém ganha uma medalha nova, "NOVA MEDALHA" e o nome
--             sobem em cima da cabeça por alguns segundos, com o som de subir
--             de nível. As raras para cima também vão para o chat geral,
--             mandadas pelo próprio jogo de quem ganhou.
-- O servidor (carteiro) manda as tags ("tags") e os avisos ("aviso"). Nada
-- disso muda o jogo: é só texto desenhado na tela.

require "PzApiPonte/Comum"
local P = PzApiPonte
local DIAG = P.ARQ_DIAG_CLIENTE

local V = {}
P.Vitrine = V

local tags = {} -- nome em minúsculas -> { t, r, g, b, p, pr, pg, pb }
local avisos = {} -- { nome, texto, r, g, b, inicio }
local MAX_AVISOS = 6

local function meuNome()
    local p = getPlayer()
    return p and string.lower(tostring(P.seguro("", function() return p:getUsername() end))) or ""
end

-- Personagens que o jogo conhece agora (inclui o próprio), por nome.
local function personagens()
    local saida = {}
    local lista = P.seguro(nil, function() return getOnlinePlayers() end)
    if lista then
        for i = 0, P.seguro(0, function() return lista:size() end) - 1 do
            local j = lista:get(i)
            local nome = j and P.seguro("", function() return j:getUsername() end) or ""
            if nome ~= "" then
                saida[string.lower(nome)] = j
            end
        end
    end
    local eu = getPlayer()
    local nome = meuNome()
    if eu and nome ~= "" then
        saida[nome] = eu
    end
    return saida
end

local function perto(eu, outro)
    if not eu or not outro then
        return false
    end
    local dx, dy = outro:getX() - eu:getX(), outro:getY() - eu:getY()
    local dz = math.abs((outro:getZ() or 0) - (eu:getZ() or 0))
    return dz <= 1 and dx * dx + dy * dy <= P.VITRINE_DISTANCIA * P.VITRINE_DISTANCIA
end

-- ---------------------------------------------------------------- som e chat
local function tocarSom()
    local ok, err = pcall(function() getSoundManager():playUISound(P.SOM_MEDALHA) end)
    P.diag(DIAG, "som", "som=" .. P.SOM_MEDALHA .. " ok=" .. tostring(ok) .. " " .. tostring(err), 2)
end

local function anunciarNoChat(texto)
    if not processGeneralMessage then
        P.diag(DIAG, "chat", "processGeneralMessage nao existe nesta versao", 1)
        return
    end
    local ok, err = pcall(processGeneralMessage, "*** Nova conquista: " .. texto .. " ***")
    P.diag(DIAG, "chat", "ok=" .. tostring(ok) .. " " .. tostring(err), 3)
end

-- ---------------------------------------------------------------- comandos do servidor
local function receberTags(args)
    if type(args) ~= "table" or type(args.lista) ~= "table" then
        return
    end
    local novas = {}
    for nome, t in pairs(args.lista) do
        if type(t) == "table" then
            novas[string.lower(tostring(nome))] = t
        end
    end
    tags = novas
end

local function receberAviso(args)
    if type(args) ~= "table" or not args.jogador or not args.texto then
        return
    end
    local nome = string.lower(tostring(args.jogador))
    local eu = getPlayer()
    local outro = personagens()[nome]
    local ehEu = nome == meuNome()
    if ehEu or (outro and perto(eu, outro)) then
        table.insert(avisos, { nome = nome, texto = P.texto(args.texto, 32), r = args.r or 1, g = args.g or 1, b = args.b or 1, inicio = P.agoraMs() })
        while #avisos > MAX_AVISOS do
            table.remove(avisos, 1)
        end
        tocarSom()
    end
    if ehEu and args.chat then
        anunciarNoChat(P.texto(args.texto, 32))
    end
end

local function aoComandoDoServidor(modulo, comando, args)
    if modulo ~= P.MODULO then
        return
    end
    if comando == "tags" then
        receberTags(args)
    elseif comando == "aviso" then
        receberAviso(args)
    end
end

-- ---------------------------------------------------------------- desenho
local function texto(fonte, x, y, s, r, g, b, a)
    local tm = getTextManager()
    tm:DrawString(fonte, x + 1, y + 1, s, 0, 0, 0, a * 0.8) -- sombra
    tm:DrawString(fonte, x, y, s, r, g, b, a)
end

local function largura(fonte, s)
    return getTextManager():MeasureStringX(fonte, s)
end

local function telaDe(idx, pers, altura)
    local x, y, z = pers:getX(), pers:getY(), pers:getZ() or 0
    return isoToScreenX(idx, x, y, z + altura), isoToScreenY(idx, x, y, z + altura)
end

local calibrado = false
local function desenharTag(idx, pers, t)
    local alfa = P.metodo(1, pers, "getAlpha", idx)
    if type(alfa) ~= "number" or alfa < 0.05 then
        return
    end
    local sx, sy = telaDe(idx, pers, P.ALTURA_TAG)
    local fonte = UIFont.Small
    local tag = t.t or ""
    local perigo = t.p and ("[" .. t.p .. "]") or ""
    local sep = (tag ~= "" and perigo ~= "") and " " or ""
    local w1, w2 = largura(fonte, tag), largura(fonte, sep .. perigo)
    local x = sx - (w1 + w2) / 2
    if tag ~= "" then
        texto(fonte, x, sy, tag, t.r or 1, t.g or 1, t.b or 1, alfa)
    end
    if perigo ~= "" then
        texto(fonte, x + w1, sy, sep .. perigo, t.pr or 1, t.pg or 0.3, t.pb or 0.3, alfa)
    end
    if not calibrado then
        calibrado = true
        P.diag(DIAG, "vitrine", P.json({ sx = sx, sy = sy, zoom = P.seguro(0, function() return getCore():getZoom(idx) end), tag = tag, perigo = perigo }), 1)
    end
end

local function desenharAviso(idx, pers, a, agora)
    local passou = (agora - a.inicio) / P.AVISO_MS
    local sx, sy = telaDe(idx, pers, P.ALTURA_AVISO)
    sy = sy - passou * 40 -- sobe devagar
    local alfa = 1
    if passou > 0.6 then
        alfa = math.max(0, 1 - (passou - 0.6) / 0.4) -- some no fim
    end
    local titulo = "NOVA MEDALHA"
    local fp, fm = UIFont.Small, UIFont.Medium
    texto(fp, sx - largura(fp, titulo) / 2, sy - 18, titulo, 1, 0.85, 0.3, alfa)
    texto(fm, sx - largura(fm, a.texto) / 2, sy, a.texto, a.r, a.g, a.b, alfa)
end

local function desenhar()
    local eu = getPlayer()
    if not eu then
        return
    end
    local idx = P.seguro(0, function() return eu:getPlayerNum() end)
    local lista = personagens()
    for nome, pers in pairs(lista) do
        local t = tags[nome]
        if t and pers ~= nil and perto(eu, pers)
            and not P.metodo(false, pers, "isInvisible") and not P.metodo(false, pers, "isGhostMode") then
            desenharTag(idx, pers, t)
        end
    end
    if #avisos > 0 then
        local agora = P.agoraMs()
        local vivos = {}
        for _, a in ipairs(avisos) do
            if agora - a.inicio < P.AVISO_MS then
                vivos[#vivos + 1] = a
                local pers = lista[a.nome]
                if pers then
                    desenharAviso(idx, pers, a, agora)
                end
            end
        end
        avisos = vivos
    end
end

local errosDesenho = 0
local function aoDesenhar()
    if errosDesenho > 20 then
        return -- algo da API do jogo mudou: para de tentar (o diagnóstico mostra o quê)
    end
    local ok, err = pcall(desenhar)
    if not ok then
        errosDesenho = errosDesenho + 1
        P.diag(DIAG, "vitrine-erro", err, 5)
    end
end

Events.OnServerCommand.Add(function(m, c, a) pcall(aoComandoDoServidor, m, c, a) end)
if Events.OnPreUIDraw then
    Events.OnPreUIDraw.Add(aoDesenhar)
elseif Events.OnPostUIDraw then
    Events.OnPostUIDraw.Add(aoDesenhar)
end

return V

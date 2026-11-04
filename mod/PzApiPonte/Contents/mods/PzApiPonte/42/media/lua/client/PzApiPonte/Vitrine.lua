-- PZ API Ponte: a vitrine. Roda no jogo de cada jogador e desenha:
--   a tag   : em cima de quem está perto, numa plaquinha com borda na cor da
--             tag, o ícone em pixel art, o texto escolhido no painel e o
--             perigo da vida atual entre colchetes ([Perigoso], [Letal]...);
--   o aviso : medalha nova. Em cima da cabeça de quem ganhou (para todos que
--             estão perto): plaquinha que "pula", brilha e solta faíscas, com o
--             ícone, "NOVA MEDALHA" e o nome. Na tela de quem ganhou, uma faixa
--             grande desce do topo ("CONQUISTA DESBLOQUEADA"). Toca o som de
--             subir de nível, e as raras para cima vão para o chat geral.
-- O servidor (carteiro) manda as tags ("tags") e os avisos ("aviso"). Nada
-- disso muda o jogo: é só desenho na tela.
--
-- Para desenhar ícone e retângulo o jogo pede um elemento de interface: a
-- vitrine cria um de 1x1 no canto da tela (não atrapalha o mouse) e desenha a
-- partir dele. Sem ele, cai no modo simples (só texto).

require "PzApiPonte/Comum"
local P = PzApiPonte
local DIAG = P.ARQ_DIAG_CLIENTE

local V = {}
P.Vitrine = V

local tags = {} -- nome em minúsculas -> { t, r, g, b, i, p, pr, pg, pb }
local avisos = {} -- em cima da cabeça: { nome, texto, rotulo, i, r, g, b, forca, inicio, semente }
local faixas = {} -- só de quem ganhou: a mesma coisa, uma de cada vez
local MAX_AVISOS = 6
local tela = nil -- elemento de interface que desenha
local DOURADO = { 1, 0.84, 0.3 }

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

-- pontosDe: "+75 pontos" (vazio quando a medalha não vale pontos).
local function pontosDe(a, antes)
    if a.pontos and a.pontos > 0 then
        return (antes or "") .. "+" .. a.pontos .. (a.pontos == 1 and " ponto" or " pontos")
    end
    return ""
end

local function duracao(a)
    return P.AVISO_MS + math.max(0, (a.forca or 1) - 2) * 1500
end

-- ---------------------------------------------------------------- pincel
local texturas = {}
local function textura(nome)
    if not nome then
        return nil
    end
    if texturas[nome] == nil then
        texturas[nome] = P.seguro(false, function() return getTexture("media/textures/PzApiPonte/" .. nome .. ".png") end) or false
        P.diag(DIAG, "textura-" .. nome, "carregou=" .. tostring(texturas[nome] ~= false), 1)
    end
    return texturas[nome] or nil
end

local function largura(fonte, s, zoom)
    return getTextManager():MeasureStringX(fonte, s) * (zoom or 1)
end

local function alturaFonte(fonte, zoom)
    return getTextManager():getFontHeight(fonte) * (zoom or 1)
end

local function texto(fonte, x, y, s, r, g, b, a, zoom)
    if tela then
        tela.javaObject:DrawText(fonte, s, x, y, zoom or 1, r, g, b, a)
    else
        getTextManager():DrawString(fonte, x, y, s, r, g, b, a)
    end
end

-- textoComSombra: sombra preta 1 px abaixo e à direita (lê em qualquer chão).
local function textoComSombra(fonte, x, y, s, r, g, b, a, zoom)
    texto(fonte, x + 1, y + 1, s, 0, 0, 0, a * 0.85, zoom)
    texto(fonte, x, y, s, r, g, b, a, zoom)
end

local function retangulo(x, y, w, h, r, g, b, a)
    if tela then
        tela:drawRect(x, y, w, h, a, r, g, b)
    end
end

local function borda(x, y, w, h, r, g, b, a)
    if tela then
        tela:drawRectBorder(x, y, w, h, a, r, g, b)
    end
end

local function imagem(nome, x, y, w, h, a)
    local tex = tela and textura(nome)
    if tex then
        tela:drawTextureScaled(tex, x, y, w, h, a, 1, 1, 1)
        return true
    end
    return false
end

local function misturar(a, b, t)
    return a + (b - a) * t
end

-- ---------------------------------------------------------------- som e chat
local function tocarSom()
    local ok, err = pcall(function() getSoundManager():playUISound(P.SOM_MEDALHA) end)
    P.diag(DIAG, "som", "som=" .. P.SOM_MEDALHA .. " ok=" .. tostring(ok) .. " " .. tostring(err), 2)
end

local function anunciarNoChat(a)
    if not processGeneralMessage then
        P.diag(DIAG, "chat", "processGeneralMessage nao existe nesta versao", 1)
        return
    end
    local rotulo = (a.rotulo and a.rotulo ~= "") and (" (" .. a.rotulo .. ")") or ""
    local ok, err = pcall(processGeneralMessage, "*** Nova conquista" .. rotulo .. ": " .. a.texto .. pontosDe(a, " ") .. " ***")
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
            t.i = P.icone(t.i)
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
    local agora = P.agoraMs()
    local a = {
        nome = nome,
        texto = P.texto(args.texto, 32),
        rotulo = P.texto(args.rotulo, 20),
        i = P.icone(args.i) or P.ICONE_PADRAO,
        pontos = math.max(0, math.floor(tonumber(args.pontos) or 0)),
        r = args.r or 1,
        g = args.g or 1,
        b = args.b or 1,
        forca = math.max(1, math.min(4, tonumber(args.forca) or 1)),
        inicio = agora,
        semente = (agora % 628) / 100,
    }
    if ehEu or (outro and perto(eu, outro)) then
        -- duas medalhas seguidas para a mesma pessoa: a segunda espera a primeira
        for _, outroAviso in ipairs(avisos) do
            if outroAviso.nome == nome then
                a.inicio = math.max(a.inicio, outroAviso.inicio + duracao(outroAviso))
            end
        end
        table.insert(avisos, a)
        while #avisos > MAX_AVISOS do
            table.remove(avisos, 1)
        end
        tocarSom()
    end
    if ehEu then
        -- a faixa grande: uma de cada vez, na fila
        local ultima = faixas[#faixas]
        local f = {}
        for k, v in pairs(a) do
            f[k] = v
        end
        if ultima then
            f.inicio = math.max(agora, ultima.inicio + duracao(ultima))
        end
        table.insert(faixas, f)
        if args.chat then
            anunciarNoChat(a)
        end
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
local function telaDe(idx, pers, altura)
    local x, y, z = pers:getX(), pers:getY(), pers:getZ() or 0
    return isoToScreenX(idx, x, y, z + altura), isoToScreenY(idx, x, y, z + altura)
end

-- faiscas: quadradinhos que saem do centro nos primeiros 1,6 s.
local function faiscas(cx, cy, a, ms, alfa, raio)
    if ms > 1600 or not tela then
        return
    end
    local p = ms / 1600
    local n = 10 + a.forca * 3
    for k = 1, n do
        local ang = (k / n) * 2 * math.pi + a.semente
        local dist = 8 + p * (raio + 10 * a.forca)
        local px, py = cx + math.cos(ang) * dist, cy + math.sin(ang) * dist * 0.75
        local tam = (k % 2 == 0) and 4 or 3
        local cor = (k % 3 == 0) and DOURADO or { a.r, a.g, a.b }
        retangulo(px - tam / 2, py - tam / 2, tam, tam, cor[1], cor[2], cor[3], (1 - p) * alfa)
    end
end

local calibrado = false
local function desenharTag(idx, pers, t)
    local alfa = P.metodo(1, pers, "getAlpha", idx)
    if type(alfa) ~= "number" or alfa < 0.05 then
        return
    end
    local sx, sy = telaDe(idx, pers, P.ALTURA_TAG)
    local fonte = UIFont.Small
    local fh = alturaFonte(fonte)
    local tag = t.t or ""
    local perigo = t.p and ("[" .. t.p .. "]") or ""
    local tamI = (tela and t.i and textura(t.i)) and 16 or 0
    local w1 = tag ~= "" and largura(fonte, tag) or 0
    local w2 = perigo ~= "" and (largura(fonte, perigo) + (tag ~= "" and 5 or 0)) or 0
    local w = 5 + (tamI > 0 and (tamI + 4) or 0) + w1 + w2 + 5
    local h = math.max(fh, tamI) + 4
    local x, y = math.floor(sx - w / 2), math.floor(sy - h)
    local r, g, b = t.r or 1, t.g or 1, t.b or 1
    if tag == "" then
        r, g, b = t.pr or 1, t.pg or 0.3, t.pb or 0.3
    end
    retangulo(x - 2, y - 2, w + 4, h + 4, r, g, b, 0.12 * alfa) -- brilho em volta
    retangulo(x, y, w, h, 0, 0, 0, 0.62 * alfa)
    retangulo(x, y, w, h, r, g, b, 0.28 * alfa)
    borda(x, y, w, h, r, g, b, alfa)
    borda(x + 1, y + 1, w - 2, h - 2, r, g, b, 0.45 * alfa)
    local cx = x + 5
    if tamI > 0 then
        imagem(t.i, cx, y + (h - tamI) / 2, tamI, tamI, alfa)
        cx = cx + tamI + 4
    end
    local ty = y + (h - fh) / 2
    if tag ~= "" then
        textoComSombra(fonte, cx, ty, tag, r, g, b, alfa)
        cx = cx + w1 + 5
    end
    if perigo ~= "" then
        textoComSombra(fonte, cx, ty, perigo, t.pr or 1, t.pg or 0.3, t.pb or 0.3, alfa)
    end
    if not calibrado then
        calibrado = true
        P.diag(DIAG, "vitrine", P.json({ sx = sx, sy = sy, tela = tela ~= nil, zoom = P.seguro(0, function() return getCore():getZoom(idx) end), tag = tag, perigo = perigo, icone = t.i }), 1)
    end
end

-- O aviso em cima da cabeça: pula ao aparecer, brilha pulsando, solta faíscas,
-- sobe devagar e some no fim.
local function desenharAviso(idx, pers, a, agora)
    local ms = agora - a.inicio
    local passou = ms / duracao(a)
    local sx, sy = telaDe(idx, pers, P.ALTURA_AVISO)
    sy = sy - passou * 30
    local escala = 1
    if ms < 180 then
        escala = 0.6 + (ms / 180) * 0.55
    elseif ms < 350 then
        escala = 1.15 - ((ms - 180) / 170) * 0.15
    end
    local alfa = passou > 0.75 and math.max(0, 1 - (passou - 0.75) / 0.25) or 1
    local pulso = 0.5 + 0.5 * math.sin(ms / 140)
    local fT, fN = UIFont.Small, UIFont.Medium
    local titulo = a.rotulo ~= "" and ("NOVA MEDALHA - " .. a.rotulo) or "NOVA MEDALHA"
    if not tela then
        local linha = a.texto .. pontosDe(a, "  ")
        textoComSombra(fT, sx - largura(fT, titulo) / 2, sy - 20, titulo, DOURADO[1], DOURADO[2], DOURADO[3], alfa)
        textoComSombra(fN, sx - largura(fN, linha) / 2, sy, linha, a.r, a.g, a.b, alfa)
        return
    end
    local tamI = math.floor(32 * escala)
    local pontos = pontosDe(a)
    local hT, hN = alturaFonte(fT), alturaFonte(fN, escala)
    local wP = pontos ~= "" and (largura(fN, pontos, escala) + 10) or 0
    local wT, wN = largura(fT, titulo), largura(fN, a.texto, escala) + wP
    local w = 8 + tamI + 8 + math.max(wT, wN) + 10
    local h = math.max(tamI, hT + hN) + 12
    local x, y = math.floor(sx - w / 2), math.floor(sy - h)
    local forte = a.forca >= 3 and 1.7 or 1
    for k = 3, 1, -1 do
        retangulo(x - k * 3, y - k * 3, w + k * 6, h + k * 6, a.r, a.g, a.b, (0.06 + 0.06 * pulso) * forte * alfa)
    end
    retangulo(x, y, w, h, 0.04, 0.04, 0.06, 0.88 * alfa)
    retangulo(x, y, w, h, a.r, a.g, a.b, 0.12 * alfa)
    borda(x, y, w, h, a.r, a.g, a.b, alfa)
    borda(x + 1, y + 1, w - 2, h - 2, a.r, a.g, a.b, 0.6 * alfa)
    imagem(a.i, x + 8, y + (h - tamI) / 2, tamI, tamI, alfa)
    local tx = x + 8 + tamI + 8
    local ty = y + (h - hT - hN) / 2
    textoComSombra(fT, tx, ty, titulo, DOURADO[1], DOURADO[2], DOURADO[3], alfa)
    textoComSombra(fN, tx, ty + hT, a.texto, a.r, a.g, a.b, alfa, escala)
    if pontos ~= "" then
        textoComSombra(fN, tx + wN - wP + 10, ty + hT, pontos, DOURADO[1], DOURADO[2], DOURADO[3], alfa, escala)
    end
    faiscas(x + 8 + tamI / 2, y + h / 2, a, ms, alfa, 30)
end

-- A faixa grande, só na tela de quem ganhou: desce do topo, fica e sobe.
local function desenharFaixa(a, agora)
    local ms = agora - a.inicio
    local dur = duracao(a)
    if ms < 0 or ms > dur then
        return
    end
    local sw = P.seguro(1280, function() return getCore():getScreenWidth() end)
    local fT, fN = UIFont.Small, UIFont.Large
    local titulo = "CONQUISTA DESBLOQUEADA"
    local rotulo = a.rotulo ~= "" and a.rotulo or "MEDALHA"
    local hT, hN = alturaFonte(fT), alturaFonte(fN)
    local tamI = 64
    local pontos = pontosDe(a)
    local wPontos = pontos ~= "" and (largura(fN, pontos) + 28) or 0
    local wTexto = math.max(largura(fT, titulo), largura(fN, a.texto), largura(fT, rotulo))
    local w = math.max(380, 18 + tamI + 16 + wTexto + wPontos + 24)
    local h = math.max(tamI, hT * 2 + hN + 4) + 20
    local entra = math.min(1, ms / 350)
    local sai = ms > dur - 450 and math.max(0, (dur - ms) / 450) or 1
    local desce = 1 - (1 - entra) ^ 3
    local x = math.floor((sw - w) / 2)
    local y = math.floor(-h + (70 + h) * desce - (1 - sai) * 40)
    local alfa = sai
    local pulso = 0.5 + 0.5 * math.sin(ms / 130)
    local r, g, b = a.r, a.g, a.b
    if a.forca >= 4 then -- lendária: a borda pisca entre a cor e o dourado
        r, g, b = misturar(a.r, DOURADO[1], pulso), misturar(a.g, DOURADO[2], pulso), misturar(a.b, DOURADO[3], pulso)
    end
    local brilho = 4 + a.forca
    for k = brilho, 1, -1 do
        retangulo(x - k * 3, y - k * 3, w + k * 6, h + k * 6, r, g, b, (0.03 + 0.04 * pulso) * alfa)
    end
    if tela then
        retangulo(x, y, w, h, 0.03, 0.03, 0.05, 0.92 * alfa)
        retangulo(x, y, w, h, r, g, b, 0.14 * alfa)
        retangulo(x, y, 6, h, r, g, b, alfa) -- faixa colorida à esquerda
        for k = 0, 2 do
            borda(x + k, y + k, w - k * 2, h - k * 2, r, g, b, (1 - k * 0.3) * alfa)
        end
    end
    local ix = x + 18
    if not imagem(a.i, ix, y + (h - tamI) / 2, tamI, tamI, alfa) then
        tamI = 0
    end
    local tx = ix + tamI + 16
    local ty = y + (h - (hT * 2 + hN + 4)) / 2
    textoComSombra(fT, tx, ty, titulo, DOURADO[1], DOURADO[2], DOURADO[3], alfa)
    textoComSombra(fN, tx, ty + hT, a.texto, a.r, a.g, a.b, alfa)
    textoComSombra(fT, tx, ty + hT + hN + 4, rotulo, a.r, a.g, a.b, 0.9 * alfa)
    if pontos ~= "" then
        -- "+75 pontos" grande e dourado, à direita, pulsando de leve
        local px = x + w - 20 - largura(fN, pontos)
        local py = y + (h - hN) / 2
        textoComSombra(fN, px, py, pontos, DOURADO[1], misturar(DOURADO[2], 1, pulso * 0.5), misturar(DOURADO[3], 0.8, pulso * 0.5), alfa)
    end
    faiscas(ix + tamI / 2, y + h / 2, a, ms, alfa, 60)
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
    local agora = P.agoraMs()
    if #avisos > 0 then
        local vivos = {}
        for _, a in ipairs(avisos) do
            if agora - a.inicio < duracao(a) then
                vivos[#vivos + 1] = a
                local pers = lista[a.nome]
                if pers and agora >= a.inicio then
                    desenharAviso(idx, pers, a, agora)
                end
            end
        end
        avisos = vivos
    end
    if #faixas > 0 then
        local f = faixas[1]
        if agora - f.inicio > duracao(f) then
            table.remove(faixas, 1)
        else
            desenharFaixa(f, agora)
        end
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

-- ---------------------------------------------------------------- tela (elemento de interface)
local function criarTela()
    if tela or not ISUIElement then
        return
    end
    local ok, err = pcall(function()
        local Classe = ISUIElement:derive("PzApiPonteTela")
        function Classe:prerender() end
        function Classe:render()
            aoDesenhar()
        end
        local t = Classe:new(0, 0, 1, 1)
        t:initialise()
        t:addToUIManager()
        t:backMost()
        P.metodo(nil, t.javaObject, "setConsumeMouseEvents", false)
        tela = t
    end)
    P.diag(DIAG, "tela", "ok=" .. tostring(ok) .. " " .. tostring(err), 2)
end

Events.OnServerCommand.Add(function(m, c, a) pcall(aoComandoDoServidor, m, c, a) end)
Events.OnGameStart.Add(criarTela)
-- Modo simples (sem o elemento de interface): só texto, pelo evento de desenho.
local function semTela()
    if not tela then
        aoDesenhar()
    end
end
if Events.OnPreUIDraw then
    Events.OnPreUIDraw.Add(semTela)
elseif Events.OnPostUIDraw then
    Events.OnPostUIDraw.Add(semTela)
end

return V

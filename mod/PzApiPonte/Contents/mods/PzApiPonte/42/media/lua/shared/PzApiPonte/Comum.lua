-- PZ API Ponte: peças usadas pelo cliente (repórter) e pelo servidor (carteiro).
--
-- O repórter roda no jogo de cada jogador e manda ao servidor o que acontece
-- com o personagem. O carteiro roda no servidor, confere e grava os arquivos
-- que a pz-api lê (Zomboid/Lua/pzapi_*.log|json). A pz-api devolve um recado
-- (pzapi_painel.txt) com a tag de cada jogador e as medalhas novas, que a
-- vitrine mostra em cima dos personagens. Nada aqui altera o jogo: o mod só
-- lê o personagem e desenha texto na tela.

PzApiPonte = PzApiPonte or {}
local P = PzApiPonte

P.MODULO = "PzApiPonte"
P.VERSAO = "0.3.0"

-- TESTE = true baixa os limites da tag (para ver funcionar no teste local).
-- Antes de publicar na Workshop, volta para false.
P.TESTE = false
-- DIAGNOSTICO grava o que funcionou e o que não funcionou na API do jogo
-- (pzapi_diag_*.txt). Fica ligado na primeira versão para calibrar.
P.DIAGNOSTICO = true

P.INTERVALO_FOTO_MS = 60000 -- foto do personagem a cada 1 min (tempo real)
P.MAX_EVENTOS_POR_MINUTO = 240 -- por jogador; o resto é descartado
P.ISCA_PERSEGUINDO = 30 -- zumbis atrás do jogador para "Isca de Zumbi"

-- Arquivos (ficam em Zomboid/Lua/ da máquina que grava).
P.ARQ_EVENTOS = "pzapi_eventos.log"
P.ARQ_FOTOS = "pzapi_fotos.json"
P.ARQ_DIAG_CLIENTE = "pzapi_diag_cliente.txt"
P.ARQ_DIAG_SERVIDOR = "pzapi_diag_servidor.txt"
P.ARQ_PAINEL = "pzapi_painel.txt" -- gravado pela pz-api: tags e medalhas novas

-- Vitrine (o que aparece em cima dos personagens).
P.VITRINE_DISTANCIA = 20 -- tiles: só quem está perto vê a tag e o aviso
P.ALTURA_TAG = 0.78 -- andares acima dos pés (1 = altura de uma parede); logo acima do nome
P.ALTURA_AVISO = 1.0
P.AVISO_MS = 7000 -- tempo do aviso de medalha nova na tela (mais 1,5 s por força acima de 2)
P.SOM_MEDALHA = "GainExperienceLevel" -- o mesmo som de subir de nível

-- Ícones em pixel art (media/textures/PzApiPonte/<nome>.png, 64x64).
P.ICONES = {
    alvo = true, carro = true, caveira = true, chave = true, coroa = true, cruz = true, escudo = true, estrela = true,
    faca = true, gota = true, lua = true, mapa = true, medalha = true, relogio = true, risada = true, zumbi = true,
}

-- icone devolve o nome se for um ícone do mod, senão nil.
function P.icone(nome)
    nome = P.texto(nome, 20)
    if P.ICONES[nome] then
        return nome
    end
    return nil
end

-- Perigo da vida atual (aparece junto da tag, entre colchetes): NPC morto
-- vale 1, jogador morto vale 3. Morreu, zera. Do maior para o menor.
P.TAGS = {
    { minimo = 150, texto = "Ceifador", r = 0.55, g = 0.0, b = 0.0 },
    { minimo = 60, texto = "Letal", r = 0.9, g = 0.15, b = 0.15 },
    { minimo = 15, texto = "Perigoso", r = 1.0, g = 0.55, b = 0.1 },
}
P.TAGS_TESTE = {
    { minimo = 6, texto = "Ceifador", r = 0.55, g = 0.0, b = 0.0 },
    { minimo = 3, texto = "Letal", r = 0.9, g = 0.15, b = 0.15 },
    { minimo = 1, texto = "Perigoso", r = 1.0, g = 0.55, b = 0.1 },
}

function P.tagDoPerigo(perigo)
    local lista = P.TESTE and P.TAGS_TESTE or P.TAGS
    for _, t in ipairs(lista) do
        if perigo >= t.minimo then
            return t
        end
    end
    return nil
end

-- seguro chama f e devolve o resultado, ou padrao se der erro (a API do jogo
-- muda entre versões: nada pode derrubar o mod).
function P.seguro(padrao, f, ...)
    local ok, r = pcall(f, ...)
    if ok and r ~= nil then
        return r
    end
    return padrao
end

-- metodo chama obj:nome(...) só se o método existir nesta versão do jogo.
-- (Chamar um método que não existe, mesmo dentro de pcall, vira erro no canto
-- da tela; olhar antes evita isso.)
function P.metodo(padrao, obj, nome, ...)
    if obj == nil then
        return padrao
    end
    local ok, f = pcall(function() return obj[nome] end)
    if not ok or f == nil then
        return padrao
    end
    local ok2, r = pcall(f, obj, ...)
    if ok2 and r ~= nil then
        return r
    end
    return padrao
end

function P.temMetodo(obj, nome)
    if obj == nil then
        return false
    end
    local ok, f = pcall(function() return obj[nome] end)
    return ok and f ~= nil
end

-- agoraMs: hora real em milissegundos.
function P.agoraMs()
    local ok, t = pcall(getTimestampMs)
    if ok and t then
        return t
    end
    ok, t = pcall(getTimestamp)
    if ok and t then
        return t * 1000
    end
    return os.time() * 1000
end

function P.arredondar(n, casas)
    if type(n) ~= "number" or n ~= n then
        return 0
    end
    local m = 10 ^ (casas or 0)
    return math.floor(n * m + 0.5) / m
end

-- texto: transforma qualquer valor do Java em texto curto e limpo.
function P.texto(v, max)
    if v == nil then
        return ""
    end
    local s = tostring(v)
    s = string.gsub(s, "[%c\"\\]", "")
    max = max or 80
    if string.len(s) > max then
        s = string.sub(s, 1, max)
    end
    return s
end

-- ---------------------------------------------------------------- JSON
local function escapar(s)
    s = string.gsub(s, "\\", "\\\\")
    s = string.gsub(s, "\"", "\\\"")
    s = string.gsub(s, "\n", "\\n")
    s = string.gsub(s, "\r", "\\r")
    s = string.gsub(s, "\t", "\\t")
    s = string.gsub(s, "%c", "")
    return s
end

local function ehLista(t)
    local n = 0
    for k, _ in pairs(t) do
        if type(k) ~= "number" then
            return false
        end
        n = n + 1
    end
    return n > 0 and t[1] ~= nil and t[n] ~= nil
end

function P.json(v, nivel)
    nivel = nivel or 0
    if nivel > 8 then
        return "null"
    end
    local tipo = type(v)
    if tipo == "nil" then
        return "null"
    elseif tipo == "boolean" then
        return v and "true" or "false"
    elseif tipo == "number" then
        if v ~= v or v == math.huge or v == -math.huge then
            return "0"
        end
        if v == math.floor(v) and math.abs(v) < 1e15 then
            return string.format("%d", v)
        end
        return tostring(P.arredondar(v, 3))
    elseif tipo == "string" then
        return "\"" .. escapar(v) .. "\""
    elseif tipo == "table" then
        local partes = {}
        if ehLista(v) then
            for i = 1, #v do
                partes[#partes + 1] = P.json(v[i], nivel + 1)
            end
            return "[" .. table.concat(partes, ",") .. "]"
        end
        local chaves = {}
        for k, _ in pairs(v) do
            chaves[#chaves + 1] = tostring(k)
        end
        table.sort(chaves)
        for _, k in ipairs(chaves) do
            local valor = v[k]
            if valor == nil then
                valor = v[tonumber(k)]
            end
            partes[#partes + 1] = "\"" .. escapar(k) .. "\":" .. P.json(valor, nivel + 1)
        end
        return "{" .. table.concat(partes, ",") .. "}"
    end
    return "\"" .. escapar(tostring(v)) .. "\""
end

-- ---------------------------------------------------------------- arquivos
function P.anexar(arquivo, linha)
    local ok, err = pcall(function()
        local w = getFileWriter(arquivo, true, true)
        w:write(linha .. "\n")
        w:close()
    end)
    return ok, err
end

function P.regravar(arquivo, conteudo)
    local ok, err = pcall(function()
        local w = getFileWriter(arquivo, true, false)
        w:write(conteudo)
        w:close()
    end)
    return ok, err
end

-- Diagnóstico: cada assunto é gravado poucas vezes, para o arquivo não crescer.
local contagemDiag = {}
function P.diag(arquivo, assunto, texto, maximo)
    if not P.DIAGNOSTICO then
        return
    end
    maximo = maximo or 3
    local n = (contagemDiag[assunto] or 0) + 1
    contagemDiag[assunto] = n
    if n > maximo then
        return
    end
    local linha = string.gsub(tostring(texto), "%c", " ")
    P.anexar(arquivo, P.agoraMs() .. " [" .. assunto .. "] " .. string.sub(linha, 1, 1500))
end

-- achatar transforma tabelas aninhadas em {"a.b.c" = valor} (só valores simples).
function P.achatar(t, prefixo, saida, nivel, max)
    saida = saida or {}
    nivel = nivel or 0
    max = max or 80
    if type(t) ~= "table" or nivel > 4 then
        return saida
    end
    for k, v in pairs(t) do
        local n = 0
        for _ in pairs(saida) do
            n = n + 1
        end
        if n >= max then
            break
        end
        local chave = (prefixo and (prefixo .. ".") or "") .. P.texto(k, 30)
        if type(v) == "table" then
            P.achatar(v, chave, saida, nivel + 1, max)
        elseif type(v) == "boolean" or type(v) == "number" or type(v) == "string" then
            saida[chave] = v
        end
    end
    return saida
end

-- separar quebra "a|b|c" em {"a", "b", "c"} (campos vazios também contam).
function P.separar(linha)
    local campos = {}
    for campo in string.gmatch(tostring(linha) .. "|", "([^|]*)|") do
        campos[#campos + 1] = campo
    end
    return campos
end

-- chavesDe lista as chaves de uma tabela Lua ou do ModData (diagnóstico).
function P.chavesDe(t, max)
    local lista = {}
    if type(t) ~= "table" then
        return lista
    end
    for k, v in pairs(t) do
        lista[#lista + 1] = tostring(k) .. ":" .. type(v)
        if #lista >= (max or 30) then
            break
        end
    end
    table.sort(lista)
    return lista
end

return P

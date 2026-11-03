-- PZ API Ponte: o repórter. Roda no jogo de cada jogador, lê o próprio
-- personagem e manda ao servidor (sendClientCommand):
--   foto   : a ficha completa, a cada 1 min (tempo real)
--   evento : mortes, curativos em outro jogador, consertos, isca, carro...
-- Só lê o personagem. A única coisa que muda é a tag acima do nome, que o
-- servidor manda.

require "PzApiPonte/Comum"
local P = PzApiPonte
local DIAG = P.ARQ_DIAG_CLIENTE

local R = {}
P.Reporter = R

local ultimaFoto = 0
local contadores = { metros_com_amigos = 0, guardou_base = 0 }
local ultimaIsca = 0
local ultimoAcerto = {}
local carroAnterior = { id = nil, x = nil, y = nil, motor = nil }
local zumbisDiagnosticados = 0

local function jogador()
    local p = getPlayer()
    if p and not p:isDead() then
        return p
    end
    return nil
end

local function enviar(comando, args)
    if isClient() or not isServer() then
        sendClientCommand(P.MODULO, comando, args)
    end
end

local function evento(tipo, dados)
    dados = dados or {}
    dados.tipo = tipo
    enviar("evento", dados)
end

-- ---------------------------------------------------------------- facção e base
local function faccaoDe(p)
    return P.seguro("", function()
        local f = Faction.getPlayerFaction(p)
        if f then
            return f:getName()
        end
        return ""
    end)
end

local function mesmaFaccao(a, b)
    local fa = faccaoDe(a)
    return fa ~= "" and fa == faccaoDe(b)
end

local function naBaseDoGrupo(p, quadrado)
    return P.seguro(false, function()
        if not quadrado then
            return false
        end
        local base = SafeHouse.getSafeHouse(quadrado)
        if not base then
            return false
        end
        return P.metodo(false, base, "playerAllowed", p)
    end)
end

-- ---------------------------------------------------------------- luz e noite
local function itemComLuz(item)
    return P.seguro(false, function()
        return item ~= nil and P.metodo(false, item, "isEmittingLight")
    end)
end

local function contextoDoJogador(p)
    local hora = P.seguro(12, function() return getGameTime():getHour() end)
    local stats = p:getStats()
    return {
        noite = hora >= 21 or hora < 5,
        luz = itemComLuz(p:getPrimaryHandItem()) or itemComLuz(p:getSecondaryHandItem()),
        furtivo = P.seguro(false, function() return p:isSneaking() end),
        vida = P.arredondar(P.seguro(100, function() return p:getBodyDamage():getOverallBodyHealth() end), 0),
        perto = P.seguro(0, function() return stats:getNumVeryCloseZombies() end),
        perseguindo = P.seguro(0, function() return stats:getNumChasingZombies() end),
        no_carro = p:getVehicle() ~= nil,
        x = math.floor(p:getX()),
        y = math.floor(p:getY()),
        z = math.floor(p:getZ()),
    }
end

local function dadosDaArma(p)
    local item = p:getPrimaryHandItem()
    local fogo = P.seguro(false, function()
        return item ~= nil and instanceof(item, "HandWeapon") and item:isRanged()
    end)
    -- Textos escritos aqui ficam sem acento: o jogo grava o arquivo num
    -- formato que estraga acentos do código do mod (os do jogo saem certos).
    local nome = item and P.texto(P.seguro("", function() return item:getDisplayName() end), 40) or "sem arma"
    if p:getVehicle() ~= nil then
        nome = "carro"
    end
    return fogo, nome
end

local function distancia(a, b)
    return P.seguro(0, function()
        local dx, dy = a:getX() - b:getX(), a:getY() - b:getY()
        return math.sqrt(dx * dx + dy * dy)
    end)
end

-- ---------------------------------------------------------------- zumbis e NPCs
-- Como o A-Life marca um NPC ainda é desconhecido: o diagnóstico grava as
-- chaves do ModData e a roupa dos primeiros mortos para descobrir.
-- O A-Life marca o corpo do NPC (um zumbi por baixo) com
-- getModData().ProjectALifeOwned == true (descrição oficial do mod).
local PISTAS_NPC = { "alife", "a_life", "npc", "bandit", "survivor", "brain", "faction" }

local function ehNPC(zumbi)
    return P.seguro(false, function()
        local md = zumbi:getModData()
        if md.ProjectALifeOwned == true then
            return true
        end
        for k, _ in pairs(md) do
            local chave = string.lower(tostring(k))
            for _, pista in ipairs(PISTAS_NPC) do
                if string.find(chave, pista, 1, true) then
                    return true
                end
            end
        end
        return false
    end)
end

-- Na 42.21 o jeito de andar vem em zombieWalkType: "slow1".."slow3",
-- "1".."5" (andam) e "sprint1".."sprint5" (corredores).
local function ehCorredor(zumbi)
    local andar = P.metodo("", zumbi, "getVariableString", "zombieWalkType")
    return string.find(string.lower(tostring(andar)), "sprint", 1, true) ~= nil
end

local function diagnosticarZumbi(zumbi, matador)
    if zumbisDiagnosticados >= 40 then
        return
    end
    zumbisDiagnosticados = zumbisDiagnosticados + 1
    local md = P.seguro({}, function() return zumbi:getModData() end)
    P.diag(DIAG, "zumbi-" .. zumbisDiagnosticados, P.json({
        classe = P.texto(zumbi, 60),
        roupa = P.metodo("?", zumbi, "getOutfitName"),
        modData = P.chavesDe(md, 40),
        ehNPC = ehNPC(zumbi),
        corredor = ehCorredor(zumbi),
        walkType = P.metodo("?", zumbi, "getVariableString", "zombieWalkType"),
        matador = P.texto(matador, 60),
    }), 1)
end

local function aoMorrerZumbi(zumbi)
    local p = jogador()
    if not p then
        return
    end
    local matador = P.seguro(nil, function() return zumbi:getAttackedBy() end)
    diagnosticarZumbi(zumbi, matador)
    if matador ~= p then
        return
    end
    local fogo, arma = dadosDaArma(p)
    local dados = contextoDoJogador(p)
    dados.alvo = ehNPC(zumbi) and "npc" or "zumbi"
    dados.corredor = ehCorredor(zumbi)
    dados.fogo = fogo
    dados.arma = arma
    dados.dist = P.arredondar(distancia(p, zumbi), 1)
    evento("morte", dados)
end

-- Morte de personagem: jogador morto por mim (PvP) ou NPC feito de IsoPlayer.
local function aoMorrerPersonagem(personagem)
    local p = jogador()
    if not p or personagem == p then
        return
    end
    if instanceof(personagem, "IsoZombie") then
        return -- já contado em OnZombieDead
    end
    local matador = P.seguro(nil, function() return personagem:getAttackedBy() end)
    P.diag(DIAG, "morte-personagem", P.json({
        classe = P.texto(personagem, 60),
        matadorEuMesmo = matador == p,
        username = P.seguro("?", function() return personagem:getUsername() end),
    }), 10)
    if matador ~= p then
        return
    end
    local fogo, arma = dadosDaArma(p)
    local dados = contextoDoJogador(p)
    local real = P.seguro(false, function()
        return instanceof(personagem, "IsoPlayer") and personagem:getOnlineID() >= 0 and personagem:getUsername() ~= nil
    end)
    if real then
        dados.alvo = "jogador"
        dados.vitima = P.texto(P.seguro("", function() return personagem:getUsername() end), 40)
        dados.mesma_faccao = mesmaFaccao(p, personagem)
    else
        dados.alvo = "npc"
    end
    dados.fogo = fogo
    dados.arma = arma
    dados.dist = P.arredondar(distancia(p, personagem), 1)
    evento("morte", dados)
end

-- Acertar outro jogador (Fogo Amigo quando é da mesma facção).
local function aoAcertar(atacante, alvo, arma, dano)
    local p = jogador()
    if not p or atacante ~= p or alvo == p then
        return
    end
    if not P.seguro(false, function() return instanceof(alvo, "IsoPlayer") and alvo:getOnlineID() >= 0 end) then
        return
    end
    local vitima = P.texto(P.seguro("", function() return alvo:getUsername() end), 40)
    local agora = P.agoraMs()
    if ultimoAcerto[vitima] and agora - ultimoAcerto[vitima] < 30000 then
        return
    end
    ultimoAcerto[vitima] = agora
    evento("acerto_jogador", { vitima = vitima, mesma_faccao = mesmaFaccao(p, alvo), dano = P.arredondar(dano or 0, 1) })
end

local function aoMorrerEu(p)
    if p ~= getPlayer() then
        return
    end
    local matador = P.seguro(nil, function() return p:getAttackedBy() end)
    local por = "outro"
    if matador then
        if instanceof(matador, "IsoZombie") then
            por = ehNPC(matador) and "npc" or "zumbi"
        elseif instanceof(matador, "IsoPlayer") then
            por = "jogador"
        end
    end
    local dados = contextoDoJogador(p)
    dados.por = por
    dados.horas = P.arredondar(P.seguro(0, function() return p:getHoursSurvived() end), 1)
    evento("morreu", dados)
end

-- ---------------------------------------------------------------- ações (curar, consertar, guardar)
local function embrulhar(classe, depois)
    local C = _G[classe]
    if not C or not C.perform then
        P.diag(DIAG, "sem-acao-" .. classe, "classe nao existe nesta versao", 1)
        return
    end
    local original = C.perform
    C.perform = function(self, ...)
        local r = original(self, ...)
        local ok, err = pcall(depois, self)
        if not ok then
            P.diag(DIAG, "erro-acao-" .. classe, err, 2)
        end
        return r
    end
end

local ACOES_DE_CURA = { "ISApplyBandage", "ISDisinfect", "ISSplint", "ISRemoveBullet", "ISRemoveGlass", "ISStitch", "ISCleanBurn" }
local ACOES_DE_CONSERTO = { "ISInstallVehiclePart", "ISRepairEngine", "ISFixVehiclePart" }

local function aoCurar(acao)
    local p = jogador()
    local outro = acao.otherPlayer
    if not p or acao.character ~= p or not outro or outro == p then
        return
    end
    if not instanceof(outro, "IsoPlayer") then
        return
    end
    evento("tratou", {
        paciente = P.texto(P.seguro("", function() return outro:getUsername() end), 40),
        acao = P.texto(acao.Type or "", 30),
        vida_paciente = P.arredondar(P.seguro(100, function() return outro:getBodyDamage():getOverallBodyHealth() end), 0),
    })
end

local function aoConsertar(acao)
    local p = jogador()
    if not p or acao.character ~= p then
        return
    end
    local peca = P.seguro("", function() return acao.part and acao.part:getId() or "" end)
    evento("conserto", { peca = P.texto(peca, 40) })
end

local CATEGORIAS_DO_GRUPO = { Food = true, FirstAid = true, Ammo = true, Medical = true }

local function aoGuardar(acao)
    local p = jogador()
    if not p or acao.character ~= p or not acao.destContainer or not acao.item then
        return
    end
    local categoria = P.metodo("", acao.item, "getDisplayCategory")
    if not CATEGORIAS_DO_GRUPO[categoria] then
        categoria = P.metodo("", acao.item, "getCategory")
        if not CATEGORIAS_DO_GRUPO[categoria] then
            return
        end
    end
    local quadrado = P.seguro(nil, function()
        local dono = acao.destContainer:getParent()
        return dono and dono:getSquare() or nil
    end)
    if quadrado and naBaseDoGrupo(p, quadrado) then
        contadores.guardou_base = contadores.guardou_base + 1
    end
end

-- ---------------------------------------------------------------- foto (ficha)
local STATS = { "HUNGER", "THIRST", "FATIGUE", "ENDURANCE", "PANIC", "STRESS", "BOREDOM", "UNHAPPINESS", "PAIN", "SICKNESS", "WETNESS", "TEMPERATURE", "INTOXICATION", "ZOMBIE_INFECTION", "MORALE" }
local STATS_ANTIGOS = { HUNGER = "getHunger", THIRST = "getThirst", FATIGUE = "getFatigue", ENDURANCE = "getEndurance", PANIC = "getPanic", STRESS = "getStress", BOREDOM = "getBoredom", PAIN = "getPain", SICKNESS = "getSickness" }

local function lerStats(p)
    local s = p:getStats()
    local saida = {}
    for _, nome in ipairs(STATS) do
        local v = P.seguro(nil, function() return s:get(CharacterStat[nome]) end)
        if v == nil and STATS_ANTIGOS[nome] then
            v = P.metodo(nil, s, STATS_ANTIGOS[nome])
        end
        if v ~= nil then
            saida[string.lower(nome)] = P.arredondar(v, 3)
        else
            P.diag(DIAG, "stat-" .. nome, "nao deu para ler", 1)
        end
    end
    return saida
end

-- Traços: a 42.13 mudou o sistema e o jeito de listar ainda não está
-- documentado. Tenta, em ordem: um método de lista no CharacterTraits, o
-- registro CharacterTrait.REGISTRY com hasTrait, e o jeito antigo (B41).
-- O que funcionar fica guardado e vai para o diagnóstico.
local jeitoTracos = nil

local function adicionarLista(lista, javaLista)
    local n = P.metodo(0, javaLista, "size")
    for i = 0, n - 1 do
        local t = P.metodo(nil, javaLista, "get", i)
        if t ~= nil then
            lista[#lista + 1] = P.texto(t, 50)
        end
    end
end

local function tracosPeloRegistro(p, lista)
    local reg = P.seguro(nil, function() return CharacterTrait.REGISTRY end)
    local valores = P.metodo(nil, reg, "values")
    local it = P.metodo(nil, valores, "iterator")
    if not it or not P.temMetodo(p, "hasTrait") then
        return
    end
    while P.metodo(false, it, "hasNext") do
        local t = P.metodo(nil, it, "next")
        if t ~= nil and P.metodo(false, p, "hasTrait", t) then
            lista[#lista + 1] = P.texto(t, 50)
        end
    end
end

local function lerTracos(p)
    local lista = {}
    local ct = P.metodo(nil, p, "getCharacterTraits")
    if jeitoTracos == nil or string.sub(jeitoTracos, 1, 3) == "ct:" then
        for _, nome in ipairs({ "getKnownTraits", "getTraits", "getAll", "getList" }) do
            if jeitoTracos == nil or jeitoTracos == "ct:" .. nome then
                local l = P.metodo(nil, ct, nome)
                if l ~= nil and P.temMetodo(l, "size") then
                    adicionarLista(lista, l)
                    if #lista > 0 then
                        jeitoTracos = "ct:" .. nome
                        return lista
                    end
                end
            end
        end
    end
    if jeitoTracos == nil or jeitoTracos == "registro" then
        tracosPeloRegistro(p, lista)
        if #lista > 0 then
            jeitoTracos = "registro"
            return lista
        end
    end
    if jeitoTracos == nil or jeitoTracos == "b41" then
        local l = P.metodo(nil, p, "getTraits")
        if l ~= nil then
            adicionarLista(lista, l)
            if #lista > 0 then
                jeitoTracos = "b41"
                return lista
            end
        end
    end
    P.diag(DIAG, "tracos", "nenhum jeito funcionou; CharacterTraits=" .. P.texto(ct, 120)
        .. " CharacterTrait=" .. tostring(CharacterTrait ~= nil), 1)
    return lista
end

local function lerProfissao(p)
    local d = p:getDescriptor()
    local prof = P.metodo(nil, d, "getCharacterProfession")
    if prof == nil then
        prof = P.metodo("", d, "getProfession")
    end
    return P.texto(prof, 50)
end

local function lerHabilidades(p)
    local lista = {}
    local ok, err = pcall(function()
        local perks = PerkFactory.PerkList
        for i = 0, perks:size() - 1 do
            local perk = perks:get(i)
            local pai = P.seguro(nil, function() return perk:getParent() end)
            local paiId = pai and P.seguro("", function() return tostring(pai:getId()) end) or ""
            if pai and paiId ~= "None" and paiId ~= "" then
                local nivel = p:getPerkLevel(perk)
                local xp = P.seguro(0, function() return p:getXp():getXP(perk) end)
                local proximo = P.metodo(0, perk, "getTotalXpForLevel", nivel + 1)
                lista[#lista + 1] = {
                    id = P.texto(perk:getId(), 40),
                    nome = P.texto(P.seguro(perk:getId(), function() return perk:getName() end), 40),
                    grupo = P.texto(paiId, 30),
                    nivel = nivel,
                    xp = P.arredondar(xp, 0),
                    xp_proximo = P.arredondar(proximo, 0),
                }
            end
        end
    end)
    if not ok then
        P.diag(DIAG, "habilidades", err, 1)
    end
    return lista
end

local function lerCorpo(p)
    local partes = {}
    local ok, err = pcall(function()
        local bd = p:getBodyDamage()
        local lista = bd:getBodyParts()
        for i = 0, lista:size() - 1 do
            local parte = lista:get(i)
            local tipo = parte:getType()
            local indice = P.seguro(i, function() return BodyPartType.ToIndex(tipo) end)
            partes[#partes + 1] = {
                parte = P.texto(tipo, 30),
                saude = P.arredondar(P.seguro(100, function() return parte:getHealth() end), 0),
                arranhao = P.seguro(false, function() return parte:scratched() end),
                corte = P.seguro(false, function() return parte:isCut() end),
                mordida = P.seguro(false, function() return parte:bitten() end),
                sangrando = P.seguro(false, function() return parte:bleeding() end),
                ferida_funda = P.seguro(false, function() return parte:deepWounded() end),
                fratura = P.seguro(0, function() return parte:getFractureTime() end) > 0,
                tala = P.seguro(false, function() return parte:isSplint() end),
                curativo = P.seguro(false, function() return parte:bandaged() end),
                curativo_sujo = P.seguro(false, function() return parte:bandaged() end) and P.metodo(false, parte, "isBandageDirty"),
                pontos = P.seguro(false, function() return parte:stitched() end),
                queimadura = P.seguro(0, function() return parte:getBurnTime() end) > 0,
                bala = P.seguro(false, function() return parte:haveBullet() end),
                vidro = P.seguro(false, function() return parte:haveGlass() end),
                infeccao = P.seguro(false, function() return parte:isInfectedWound() end),
                protecao_mordida = P.arredondar(P.seguro(0, function() return p:getBodyPartClothingDefense(indice, true, false) end), 0),
                protecao_arranhao = P.arredondar(P.seguro(0, function() return p:getBodyPartClothingDefense(indice, false, false) end), 0),
            }
        end
    end)
    if not ok then
        P.diag(DIAG, "corpo", err, 1)
    end
    return partes
end

local function lerRoupas(p)
    local lista = {}
    pcall(function()
        local wi = p:getWornItems()
        for i = 0, wi:size() - 1 do
            local w = wi:get(i)
            lista[#lista + 1] = {
                ["local"] = P.texto(w:getLocation(), 40),
                nome = P.texto(w:getItem():getDisplayName(), 50),
            }
        end
    end)
    return lista
end

-- The Only Cure guarda as amputações no ModData do jogador; o formato exato
-- sai do diagnóstico. Por enquanto vão os valores simples da primeira camada.
local function lerTOC(p)
    local saida = {}
    pcall(function()
        local md = p:getModData()
        for k, v in pairs(md) do
            local chave = string.lower(tostring(k))
            if string.find(chave, "toc", 1, true) or string.find(chave, "onlycure", 1, true) or string.find(chave, "amput", 1, true) then
                if type(v) == "table" then
                    P.achatar(v, P.texto(k, 20), saida, 0, 80)
                else
                    saida[P.texto(k, 40)] = v
                end
            end
        end
    end)
    return saida
end

local function montarFoto(p)
    local d = p:getDescriptor()
    local bd = p:getBodyDamage()
    local veiculo = p:getVehicle()
    local _, arma = dadosDaArma(p)
    return {
        versao = P.VERSAO,
        nome = P.texto(P.seguro("", function() return d:getForename() .. " " .. d:getSurname() end), 60),
        profissao = lerProfissao(p),
        tracos = lerTracos(p),
        horas_vivo = P.arredondar(P.seguro(0, function() return p:getHoursSurvived() end), 1),
        zumbis = P.seguro(0, function() return p:getZombieKills() end),
        sobreviventes = P.metodo(0, p, "getSurvivorKills"),
        saude = P.arredondar(P.seguro(100, function() return bd:getOverallBodyHealth() end), 0),
        infectado = P.seguro(false, function() return bd:IsInfected() end),
        peso = P.arredondar(P.seguro(0, function() return p:getNutrition():getWeight() end), 1),
        carga = P.arredondar(P.seguro(0, function() return p:getInventoryWeight() end), 1),
        carga_max = P.arredondar(P.seguro(0, function() return p:getMaxWeight() end), 1),
        arma = arma,
        stats = lerStats(p),
        corpo = lerCorpo(p),
        roupas = lerRoupas(p),
        habilidades = lerHabilidades(p),
        toc = lerTOC(p),
        faccao = faccaoDe(p),
        na_base = naBaseDoGrupo(p, p:getCurrentSquare()),
        veiculo = veiculo ~= nil,
        x = math.floor(p:getX()),
        y = math.floor(p:getY()),
        z = math.floor(p:getZ()),
        contadores = { metros_com_amigos = math.floor(contadores.metros_com_amigos), guardou_base = contadores.guardou_base },
    }
end

-- ---------------------------------------------------------------- carro e isca (todo tique)
local function passageirosAmigos(veiculo, p)
    return P.seguro(0, function()
        local n = 0
        for assento = 0, veiculo:getMaxPassengers() - 1 do
            local c = veiculo:getCharacter(assento)
            if c and c ~= p and instanceof(c, "IsoPlayer") then
                n = n + 1
            end
        end
        return n
    end)
end

local ultimoTique = 0
local oiConfirmado = false
local tentativasOi = 0
local proximoOi = 0
local function aoTique()
    local agora = P.agoraMs()
    if agora - ultimoTique < 1000 then
        return
    end
    ultimoTique = agora
    local p = jogador()
    if not p then
        return
    end

    -- "Oi" ao servidor: registra a entrada e pede a tag. Logo ao entrar a
    -- conexão pode ainda não estar pronta, então repete a cada 20 s até o
    -- servidor responder (no máximo 10 vezes).
    if not oiConfirmado and tentativasOi < 10 and agora >= proximoOi then
        tentativasOi = tentativasOi + 1
        proximoOi = agora + 20000
        pcall(enviar, "oi", { versao = P.VERSAO, tentativa = tentativasOi })
    end

    -- Carro: metros dirigidos com 2+ amigos e motor destruído na batida.
    local veiculo = p:getVehicle()
    if veiculo and P.seguro(nil, function() return veiculo:getDriver() end) == p then
        local id = P.seguro(0, function() return veiculo:getId() end)
        local x, y = p:getX(), p:getY()
        if carroAnterior.id == id and carroAnterior.x then
            local dx, dy = x - carroAnterior.x, y - carroAnterior.y
            local metros = math.sqrt(dx * dx + dy * dy)
            if metros < 60 and passageirosAmigos(veiculo, p) >= 2 then
                contadores.metros_com_amigos = contadores.metros_com_amigos + metros
            end
        end
        local motor = P.seguro(nil, function() return veiculo:getPartById("Engine"):getCondition() end)
        if carroAnterior.id == id and carroAnterior.motor and carroAnterior.motor > 0 and motor == 0 then
            evento("carro_destruido", { carro = P.texto(P.metodo("", veiculo, "getScriptName"), 50) })
        end
        carroAnterior = { id = id, x = x, y = y, motor = motor }
    else
        carroAnterior = { id = nil }
    end

    -- Isca de Zumbi: muitos zumbis atrás ao mesmo tempo (no máximo 1 a cada 10 min).
    local perseguindo = P.seguro(0, function() return p:getStats():getNumChasingZombies() end)
    if perseguindo >= P.ISCA_PERSEGUINDO and agora - ultimaIsca > 600000 then
        ultimaIsca = agora
        evento("isca", { perseguindo = perseguindo })
    end

    if agora - ultimaFoto >= P.INTERVALO_FOTO_MS then
        ultimaFoto = agora
        local ok, foto = pcall(montarFoto, p)
        if ok then
            enviar("foto", foto)
        else
            P.diag(DIAG, "foto", foto, 3)
        end
    end
end

-- ---------------------------------------------------------------- tag vinda do servidor
local function aplicarTag(args)
    local p = getPlayer()
    if not p or type(args) ~= "table" then
        return
    end
    pcall(function()
        if args.texto and args.texto ~= "" then
            p:setTagPrefix(args.texto)
            p:setTagColor(ColorInfo.new(args.r or 1, args.g or 1, args.b or 1, 1))
            p:setShowTag(true)
        else
            p:setTagPrefix("")
            p:setShowTag(false)
        end
    end)
    local ok, err = pcall(function() sendPlayerExtraInfo(p) end)
    P.diag(DIAG, "tag", "tag=" .. tostring(args.texto) .. " sendPlayerExtraInfo=" .. tostring(ok) .. " " .. tostring(err), 5)
end

local function aoComandoDoServidor(modulo, comando, args)
    if modulo ~= P.MODULO then
        return
    end
    if comando == "tag" then
        if type(args) == "table" and args.oi then
            oiConfirmado = true
        end
        aplicarTag(args)
    end
end

-- ---------------------------------------------------------------- início
local function diagnosticarInicio()
    local p = getPlayer()
    if not p then
        return
    end
    P.diag(DIAG, "inicio", P.json({
        versao = P.VERSAO,
        isClient = isClient(),
        isServer = isServer(),
        CharacterStat = CharacterStat ~= nil,
        Faction = Faction ~= nil,
        SafeHouse = SafeHouse ~= nil,
        modDataJogador = P.chavesDe(P.seguro({}, function() return p:getModData() end), 40),
        profissao = lerProfissao(p),
        tracos = lerTracos(p),
        jeitoTracos = jeitoTracos or "nenhum",
    }), 1)
end

local function aoIniciar()
    for _, classe in ipairs(ACOES_DE_CURA) do
        embrulhar(classe, aoCurar)
    end
    for _, classe in ipairs(ACOES_DE_CONSERTO) do
        embrulhar(classe, aoConsertar)
    end
    embrulhar("ISInventoryTransferAction", aoGuardar)
    pcall(diagnosticarInicio)
    proximoOi = P.agoraMs() + 10000 -- primeiro "oi" 10 s depois de entrar
    ultimaFoto = P.agoraMs() - P.INTERVALO_FOTO_MS + 15000 -- primeira foto 15 s depois de entrar
end

Events.OnGameStart.Add(aoIniciar)
Events.OnZombieDead.Add(function(z) pcall(aoMorrerZumbi, z) end)
Events.OnCharacterDeath.Add(function(c) pcall(aoMorrerPersonagem, c) end)
Events.OnPlayerDeath.Add(function(p) pcall(aoMorrerEu, p) end)
Events.OnWeaponHitCharacter.Add(function(a, b, c, d) pcall(aoAcertar, a, b, c, d) end)
Events.OnTick.Add(function() local ok, err = pcall(aoTique) if not ok then P.diag(DIAG, "tique", err, 3) end end)
Events.OnServerCommand.Add(aoComandoDoServidor)

return R

package mundo

import (
	"strconv"
)

// destaque é uma opção do SandboxVars que vale mostrar logo de cara, com um
// rótulo curto em português. O texto do valor vem do próprio arquivo (ver
// Opcao); formato só ajusta números soltos (multiplicador, dia, horas).
type destaque struct {
	chave, grupo, rotulo string
	formato              func(valor, texto string) string
}

const (
	grupoZumbis = "Zumbis"
	grupoMundo  = "Mundo"
	grupoLoot   = "Loot e progresso"
)

var destaques = []destaque{
	{"Zombies", grupoZumbis, "População de zumbis", nil},
	{"ZombieConfig.PopulationMultiplier", grupoZumbis, "Multiplicador de população", multiplicador},
	{"ZombieRespawn", grupoZumbis, "Reaparecimento de zumbis", nil},
	{"ZombieLore.Speed", grupoZumbis, "Velocidade", nil},
	{"ZombieLore.Strength", grupoZumbis, "Força", nil},
	{"ZombieLore.Toughness", grupoZumbis, "Resistência", nil},
	{"ZombieLore.Transmission", grupoZumbis, "Como a infecção passa", nil},
	{"ZombieLore.Mortality", grupoZumbis, "Tempo até virar zumbi", nil},
	{"ZombieLore.Cognition", grupoZumbis, "Inteligência", nil},
	{"ZombieLore.Memory", grupoZumbis, "Memória", nil},
	{"ZombieLore.Sight", grupoZumbis, "Visão", nil},
	{"ZombieLore.Hearing", grupoZumbis, "Audição", nil},

	{"DayLength", grupoMundo, "Duração de um dia", nil},
	{"StartMonth", grupoMundo, "Mês de início", nil},
	{"WaterShut", grupoMundo, "Quando a água acaba", nil},
	{"WaterShutModifier", grupoMundo, "Água acaba no", dia},
	{"ElecShut", grupoMundo, "Quando a luz acaba", nil},
	{"ElecShutModifier", grupoMundo, "Luz acaba no", dia},
	{"Helicopter", grupoMundo, "Evento do helicóptero", nil},
	{"CarSpawnRate", grupoMundo, "Quantidade de carros", nil},
	{"InjurySeverity", grupoMundo, "Gravidade dos ferimentos", nil},
	{"FoodRotSpeed", grupoMundo, "Comida apodrece", nil},

	{"FoodLootNew", grupoLoot, "Loot de comida", multiplicador},
	{"WeaponLootNew", grupoLoot, "Loot de armas", multiplicador},
	{"LiteratureLootNew", grupoLoot, "Loot de livros", multiplicador},
	{"HoursForLootRespawn", grupoLoot, "Loot reaparece", horasOuNunca},
	{"MultiplierConfig.Global", grupoLoot, "Velocidade de XP", multiplicador},
}

func destacar(opcoes []Opcao) []Regra {
	porChave := map[string]Opcao{}
	for _, o := range opcoes {
		porChave[o.Chave] = o
	}
	regras := []Regra{}
	for _, d := range destaques {
		o, ok := porChave[d.chave]
		if !ok {
			continue
		}
		texto := o.Texto
		if d.formato != nil {
			texto = d.formato(o.Valor, o.Texto)
		}
		regras = append(regras, Regra{Grupo: d.grupo, Rotulo: d.rotulo, Texto: texto, Descricao: o.Descricao})
	}
	return regras
}

func multiplicador(valor, texto string) string {
	if _, err := strconv.ParseFloat(valor, 64); err != nil {
		return texto
	}
	return texto + "×"
}

// dia: -1 no jogo significa "nunca acaba".
func dia(valor, texto string) string {
	n, err := strconv.Atoi(valor)
	switch {
	case err != nil:
		return texto
	case n < 0:
		return "nunca"
	default:
		return "dia " + valor
	}
}

func horasOuNunca(valor, texto string) string {
	n, err := strconv.Atoi(valor)
	switch {
	case err != nil:
		return texto
	case n <= 0:
		return "nunca"
	default:
		return "a cada " + valor + " h"
	}
}

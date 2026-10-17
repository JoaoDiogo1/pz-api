package demo

import (
	"os"
	"path/filepath"
)

// arquivosMundo são um servertest.ini e um SandboxVars de mentira, no formato
// que o jogo grava, para o cartão "Antes de entrar" funcionar no modo demo.
var arquivosMundo = map[string]string{
	"Server/servertest.ini": "Password=nao-aparece-no-painel\nMods=Viewpoint;ZombieBuddy;ModLocal\nWorkshopItems=3809306528;3812612054\nMap=Muldraugh, KY\n",
	"Server/servertest_SandboxVars.lua": `SandboxVars = {
    VERSION = 6,
    -- População de zumbis. Padrão = Normal
    -- 1 = Louca
    -- 4 = Normal
    Zombies = 4,
    -- Quanto tempo até a água acabar. Mín.: -1 Máx.: 2147483647 Padrão: 14
    WaterShutModifier = 14,
    ElecShutModifier = 14,
    -- Qualquer alimento que possa apodrecer. Mín.: 0,00 Máx.: 4,00 Padrão: 0,80
    FoodLootNew = 0.8,
    HoursForLootRespawn = 0,
    ZombieLore = {
        -- Velocidade de movimento dos zumbis. Padrão = Aleatório
        -- 1 = Corredores
        -- 3 = Desajeitados
        -- 4 = Aleatório
        Speed = 4,
    },
    ZombieConfig = {
        PopulationMultiplier = 0.65,
    },
}
`,
	"workshop/3809306528/mods/Viewpoint/42/mod.info": "name=Project Viewpoint\nid=Viewpoint\n",
	"workshop/3812612054/mods/ZombieBuddy/mod.info":  "name=ZombieBuddy\nid=ZombieBuddy\n",
	"server-console.txt":                             "LOG  : General > version=42.20.3 demo=true\n",
}

// NewMundo grava os arquivos de exemplo numa pasta temporária e devolve os
// caminhos do .ini, da pasta da Workshop e do console.
func NewMundo() (ini, workshop, console string, err error) {
	pasta, err := os.MkdirTemp("", "pz-demo-mundo")
	if err != nil {
		return "", "", "", err
	}
	for nome, conteudo := range arquivosMundo {
		caminho := filepath.Join(pasta, nome)
		if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
			return "", "", "", err
		}
		if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
			return "", "", "", err
		}
	}
	return filepath.Join(pasta, "Server", "servertest.ini"), filepath.Join(pasta, "workshop"), filepath.Join(pasta, "server-console.txt"), nil
}

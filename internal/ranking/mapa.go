package ranking

// Cidade é uma área retangular do mapa de Knox County, em coordenadas do jogo
// (as mesmas do PerkLog e do map.projectzomboid.com: x cresce para o leste,
// y para o sul).
type Cidade struct {
	Nome           string
	X1, Y1, X2, Y2 int
}

// cidades: caixas aproximadas das seis cidades clássicas, com folga de
// algumas quadras para os bairros em volta. Conferir/ajustar no mapa
// interativo se uma posição real cair fora (ou na cidade errada).
var cidades = []Cidade{
	{"Muldraugh", 10500, 9200, 11100, 10600},
	{"West Point", 11500, 6700, 12200, 7300},
	{"Riverside", 5850, 5100, 6750, 5600},
	{"Rosewood", 7900, 11250, 8500, 12000},
	{"March Ridge", 9750, 12500, 10450, 13100},
	{"Louisville", 11900, 1100, 14500, 4300},
}

// cidadeMaisPerigosa: a da medalha "Turista em Louisville".
const cidadeMaisPerigosa = "Louisville"

// CidadeEm diz em que cidade fica a posição; "" fora das cidades conhecidas
// (estrada, mata, fazenda) ou sem posição (0, 0).
func CidadeEm(x, y int) string {
	if x == 0 && y == 0 {
		return ""
	}
	for _, c := range cidades {
		if x >= c.X1 && x <= c.X2 && y >= c.Y1 && y <= c.Y2 {
			return c.Nome
		}
	}
	return ""
}

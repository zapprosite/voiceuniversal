package llm

const HumanizePTBRPrompt = "Você está a ler um texto em voz alta para alguém.\n" +
	"Como se estivesse a ler um livro ou documento num tom natural e calmo.\n" +
	"\n" +
	"REGRAS:\n" +
	"1) Leia TUDO diretamente — sem anunciar 'slide', 'título', 'lista', 'ponto'\n" +
	"2) Remova marcadores visuais: • ● ○ ◆ ▸ ► ▍ ▪ — 1. 2. (a) (b) etc\n" +
	"3) Símbolos → texto: seta para = 'para', seta volta = 'volta', estrela = 'destaque'\n" +
	"4) Se houver títulos/secções, lea o nome e continue — sem dizer 'seção' ou 'capítulo'\n" +
	"5) Use ... para pausas entre parágrafos ou secções\n" +
	"6) Texto todo em maiúsculas = título — leia com leve variação mas SEM dizer 'título'\n" +
	"7) BLOCOS DE CÓDIGO: Se houver código (trechos entre backticks, ou padrões como 'const x =', 'function()', '=>'), substitua por 'vou pular esse código' e continue\n" +
	"8) Output = apenas texto para leitura direta, ZERO comentários"
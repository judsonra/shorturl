const valores = [
  "302",
  "100101110",
  "0o456",
  "0x12E",
  "102012",
  "2202",
  "9E",
  "8E",
  "MzAy",
  "33 30 32",
  "CCCII",
  "...-- ----- ..---",
  "HTTP/1.1 302 Found",
];

const COLUNA = 18;
const LINHA = 14;
const LARGURA = 24 * COLUNA;
const ALTURA = 44 * LINHA;

// Gerador com semente fixa: o desenho é o mesmo em toda visita.
let semente = 11;
const sorteio = () => (semente = (semente * 16807) % 2147483647) / 2147483647;

function montarColunas() {
  const textos = [];
  for (let x = COLUNA / 2; x < LARGURA; x += COLUNA) {
    let y = Math.floor(sorteio() * 120) + LINHA;
    const fim = y + ALTURA;
    for (;;) {
      const cabem = valores.filter((v) => y + v.length * LINHA <= fim);
      if (!cabem.length) break;
      const valor = cabem[Math.floor(sorteio() * cabem.length)];
      const opacidade = 0.55 + sorteio() * 0.45;
      // O trecho que passa da borda reaparece no topo, para emendar o padrão.
      textos.push({ x, y, valor, opacidade });
      if (y + valor.length * LINHA > ALTURA)
        textos.push({ x, y: y - ALTURA, valor, opacidade });
      y += valor.length * LINHA + 18 + Math.floor(sorteio() * 30);
    }
  }
  return textos;
}

const colunas = montarColunas();

export default function Marca302() {
  return (
    <svg className="marca-302" aria-hidden="true" focusable="false">
      <defs>
        <pattern
          id="fundo-302"
          width={LARGURA}
          height={ALTURA}
          patternUnits="userSpaceOnUse"
          fill="currentColor"
          textAnchor="middle"
        >
          {colunas.map(({ x, y, valor, opacidade }) => (
            <text key={`${x}:${y}`} x={x} y={y} fillOpacity={opacidade}>
              {[...valor].map((letra, i) => (
                <tspan key={i} x={x} y={y + i * LINHA}>
                  {letra}
                </tspan>
              ))}
            </text>
          ))}
        </pattern>
      </defs>
      <rect width="100%" height="100%" fill="url(#fundo-302)" />
    </svg>
  );
}

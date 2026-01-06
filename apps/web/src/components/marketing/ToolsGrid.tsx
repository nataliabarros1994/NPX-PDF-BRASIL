import Link from 'next/link';
import {
  Layers,
  Scissors,
  Minimize2,
  Image,
  FileImage,
  RotateCw,
  LucideIcon,
} from 'lucide-react';

/**
 * Tool item interface for the tools grid
 */
interface Tool {
  /** Display name of the tool (in Portuguese for UI) */
  name: string;
  /** Brief description of what the tool does */
  description: string;
  /** URL path to the tool page */
  href: string;
  /** Lucide icon component */
  icon: LucideIcon;
  /** Tailwind background color class */
  color: string;
}

/**
 * Available PDF tools configuration
 * MVP Phase 1 tools as defined in CLAUDE.md roadmap
 */
const tools: Tool[] = [
  {
    name: 'Juntar PDF',
    description: 'Combine múltiplos arquivos PDF em um único documento',
    href: '/juntar-pdf',
    icon: Layers,
    color: 'bg-blue-500',
  },
  {
    name: 'Dividir PDF',
    description: 'Separe páginas ou extraia seções do seu PDF',
    href: '/dividir-pdf',
    icon: Scissors,
    color: 'bg-purple-500',
  },
  {
    name: 'Comprimir PDF',
    description: 'Reduza o tamanho do arquivo mantendo a qualidade',
    href: '/comprimir-pdf',
    icon: Minimize2,
    color: 'bg-green-500',
  },
  {
    name: 'PDF para JPG',
    description: 'Converta cada página do PDF em uma imagem JPG',
    href: '/pdf-para-jpg',
    icon: Image,
    color: 'bg-orange-500',
  },
  {
    name: 'JPG para PDF',
    description: 'Transforme suas imagens em um documento PDF',
    href: '/jpg-para-pdf',
    icon: FileImage,
    color: 'bg-pink-500',
  },
  {
    name: 'Rotacionar PDF',
    description: 'Gire páginas do seu PDF em qualquer direção',
    href: '/rotacionar-pdf',
    icon: RotateCw,
    color: 'bg-teal-500',
  },
];

/**
 * Tools Grid Component
 *
 * Displays all available PDF tools in a responsive grid layout.
 * Each tool card shows:
 * - Colored icon representing the tool
 * - Tool name and description
 * - Hover effects with arrow indicator
 *
 * Responsive breakpoints:
 * - Mobile: 1 column
 * - Tablet (sm): 2 columns
 * - Desktop (lg): 3 columns
 *
 * @returns Grid section with tool cards
 */
export function ToolsGrid() {
  return (
    <section id="tools" className="py-16 sm:py-20 lg:py-32">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        {/* Section header */}
        <div className="text-center">
          <h2 className="text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
            Todas as Ferramentas que Você Precisa
          </h2>
          <p className="mx-auto mt-4 max-w-2xl text-lg text-muted-foreground">
            Escolha uma ferramenta e comece a trabalhar com seus PDFs agora mesmo.
            Sem cadastro, sem complicação.
          </p>
        </div>

        {/* Tools grid */}
        <div className="mt-16 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {tools.map((tool) => (
            <Link
              key={tool.name}
              href={tool.href}
              className="group relative rounded-xl border border-border bg-background p-6 transition-all hover:border-primary/50 hover:shadow-lg"
            >
              {/* Icon */}
              <div
                className={`inline-flex h-12 w-12 items-center justify-center rounded-lg ${tool.color}`}
              >
                <tool.icon className="h-6 w-6 text-white" />
              </div>

              {/* Content */}
              <h3 className="mt-4 text-lg font-semibold text-foreground group-hover:text-primary">
                {tool.name}
              </h3>
              <p className="mt-2 text-sm text-muted-foreground">
                {tool.description}
              </p>

              {/* Arrow indicator */}
              <div className="absolute right-6 top-6 text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100">
                →
              </div>
            </Link>
          ))}
        </div>

        {/* More tools coming soon */}
        <div className="mt-12 text-center">
          <p className="text-sm text-muted-foreground">
            Mais ferramentas em breve: Word para PDF, Excel para PDF, Marca d&apos;água e muito mais!
          </p>
        </div>
      </div>
    </section>
  );
}

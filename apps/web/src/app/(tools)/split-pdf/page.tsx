// app/(tools)/split-pdf/page.tsx

import type { Metadata } from 'next';
import { SplitPdfTool } from './components/SplitPdfTool';
import { SeoContent } from './components/SeoContent';

export const metadata: Metadata = {
  title: 'Dividir PDF Online Gratis - Rapido e Seguro | PDF Brasil',
  description:
    'Divida seu PDF em multiplos arquivos. Separe por paginas, intervalos ou quantidade. Gratis, rapido e sem cadastro.',
  keywords:
    'dividir pdf, split pdf, separar pdf, dividir pdf online, separar paginas pdf',
  openGraph: {
    title: 'Dividir PDF Online Gratis | PDF Brasil',
    description:
      'Ferramenta gratuita para dividir PDFs. Rapida, segura e sem cadastro.',
    type: 'website',
    locale: 'pt_BR',
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function SplitPdfPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      {/* Hero Section */}
      <div className="text-center mb-12 space-y-4">
        <h1 className="text-4xl md:text-5xl font-bold tracking-tight">
          Dividir PDF Online - Gratis e Seguro
        </h1>
        <p className="text-lg md:text-xl text-muted-foreground max-w-3xl mx-auto">
          Separe seu PDF em multiplos arquivos. Escolha dividir por paginas,
          intervalos personalizados ou quantidade.
        </p>
      </div>

      {/* Ferramenta */}
      <SplitPdfTool />

      {/* Conteudo SEO */}
      <SeoContent />
    </div>
  );
}

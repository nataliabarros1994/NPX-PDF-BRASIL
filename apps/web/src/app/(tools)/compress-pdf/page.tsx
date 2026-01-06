// app/(tools)/compress-pdf/page.tsx

import type { Metadata } from 'next';
import { CompressPdfTool } from './components/CompressPdfTool';
import { SeoContent } from './components/SeoContent';

export const metadata: Metadata = {
  title: 'Comprimir PDF Online Gratis - Reduza o Tamanho | PDF Brasil',
  description:
    'Comprima seus arquivos PDF sem perder qualidade. Reduza o tamanho em ate 90%. Gratis, rapido e sem cadastro.',
  keywords:
    'comprimir pdf, compress pdf, reduzir pdf, diminuir pdf, comprimir pdf online',
  openGraph: {
    title: 'Comprimir PDF Online Gratis | PDF Brasil',
    description:
      'Ferramenta gratuita para comprimir PDFs. Rapida, segura e sem cadastro.',
    type: 'website',
    locale: 'pt_BR',
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function CompressPdfPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      {/* Hero Section */}
      <div className="text-center mb-12 space-y-4">
        <h1 className="text-4xl md:text-5xl font-bold tracking-tight">
          Comprimir PDF Online - Gratis e Seguro
        </h1>
        <p className="text-lg md:text-xl text-muted-foreground max-w-3xl mx-auto">
          Reduza o tamanho dos seus arquivos PDF mantendo a qualidade.
          Ideal para enviar por email ou fazer upload.
        </p>
      </div>

      {/* Ferramenta */}
      <CompressPdfTool />

      {/* Conteudo SEO */}
      <SeoContent />
    </div>
  );
}

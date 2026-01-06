// app/(tools)/rotate-pdf/page.tsx

import type { Metadata } from 'next';
import { RotatePdfTool } from './components/RotatePdfTool';
import { SeoContent } from './components/SeoContent';

export const metadata: Metadata = {
  title: 'Rotacionar PDF Online Gratis - Gire Paginas | PDF Brasil',
  description:
    'Gire as paginas do seu PDF em 90, 180 ou 270 graus. Gratis, rapido e sem cadastro.',
  keywords:
    'rotacionar pdf, girar pdf, rotate pdf, virar pdf, rotacionar pagina pdf',
  openGraph: {
    title: 'Rotacionar PDF Online Gratis | PDF Brasil',
    description:
      'Ferramenta gratuita para rotacionar PDFs. Rapida, segura e sem cadastro.',
    type: 'website',
    locale: 'pt_BR',
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function RotatePdfPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center mb-12 space-y-4">
        <h1 className="text-4xl md:text-5xl font-bold tracking-tight">
          Rotacionar PDF Online - Gratis e Seguro
        </h1>
        <p className="text-lg md:text-xl text-muted-foreground max-w-3xl mx-auto">
          Gire as paginas do seu PDF na direcao desejada.
          Corrija documentos escaneados de cabeca para baixo.
        </p>
      </div>

      <RotatePdfTool />
      <SeoContent />
    </div>
  );
}

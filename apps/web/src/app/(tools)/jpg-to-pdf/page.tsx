// app/(tools)/jpg-to-pdf/page.tsx

import type { Metadata } from 'next';
import { JpgToPdfTool } from './components/JpgToPdfTool';
import { SeoContent } from './components/SeoContent';

export const metadata: Metadata = {
  title: 'JPG para PDF Online Gratis - Converter Imagem em PDF | PDF Brasil',
  description:
    'Converta suas imagens JPG, PNG ou WEBP em um documento PDF. Gratis, rapido e sem cadastro.',
  keywords:
    'jpg para pdf, imagem para pdf, converter jpg em pdf, png para pdf, foto para pdf',
  openGraph: {
    title: 'JPG para PDF Online Gratis | PDF Brasil',
    description:
      'Ferramenta gratuita para converter imagens em PDF. Rapida, segura e sem cadastro.',
    type: 'website',
    locale: 'pt_BR',
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function JpgToPdfPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center mb-12 space-y-4">
        <h1 className="text-4xl md:text-5xl font-bold tracking-tight">
          JPG para PDF Online - Gratis e Seguro
        </h1>
        <p className="text-lg md:text-xl text-muted-foreground max-w-3xl mx-auto">
          Converta suas imagens em um documento PDF. Suporta JPG, PNG, WEBP e outros formatos.
          Arraste para reordenar as paginas.
        </p>
      </div>

      <JpgToPdfTool />
      <SeoContent />
    </div>
  );
}

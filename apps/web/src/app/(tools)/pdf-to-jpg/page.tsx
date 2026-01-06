// app/(tools)/pdf-to-jpg/page.tsx

import type { Metadata } from 'next';
import { PdfToJpgTool } from './components/PdfToJpgTool';
import { SeoContent } from './components/SeoContent';

export const metadata: Metadata = {
  title: 'PDF para JPG Online Gratis - Converter PDF em Imagem | PDF Brasil',
  description:
    'Converta paginas do seu PDF em imagens JPG ou PNG. Alta qualidade, gratis e sem cadastro.',
  keywords:
    'pdf para jpg, pdf to jpg, converter pdf em imagem, pdf para png, extrair imagem pdf',
  openGraph: {
    title: 'PDF para JPG Online Gratis | PDF Brasil',
    description:
      'Ferramenta gratuita para converter PDF em imagens. Rapida, segura e sem cadastro.',
    type: 'website',
    locale: 'pt_BR',
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function PdfToJpgPage() {
  return (
    <div className="container mx-auto px-4 py-8">
      <div className="text-center mb-12 space-y-4">
        <h1 className="text-4xl md:text-5xl font-bold tracking-tight">
          PDF para JPG Online - Gratis e Seguro
        </h1>
        <p className="text-lg md:text-xl text-muted-foreground max-w-3xl mx-auto">
          Converta cada pagina do seu PDF em uma imagem de alta qualidade.
          Escolha entre JPG ou PNG.
        </p>
      </div>

      <PdfToJpgTool />
      <SeoContent />
    </div>
  );
}

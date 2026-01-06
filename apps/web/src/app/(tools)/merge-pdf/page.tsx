/**
 * Merge PDF Page
 *
 * Tool page for combining multiple PDF files into a single document.
 * This is one of the 6 MVP tools defined in CLAUDE.md roadmap.
 *
 * Features:
 * - Drag and drop file upload
 * - Reorder files before merging
 * - Progress indicator during processing
 * - Download result when complete
 *
 * SEO optimized with metadata for search engines.
 *
 * @see MergePdfTool - Main tool component
 * @see SeoContent - Below-fold SEO content
 */

import type { Metadata } from 'next';
import { MergePdfTool } from './components/MergePdfTool';
import { SeoContent } from './components/SeoContent';

/**
 * Page metadata for SEO optimization
 * Targets keywords: unir pdf, merge pdf, combinar pdf, juntar pdf
 */
export const metadata: Metadata = {
  title: 'Unir PDF Online Grátis - Rápido e Seguro | PDF Brasil',
  description:
    'Una múltiplos arquivos PDF em um único documento. Grátis, rápido e sem cadastro. Processe até 3 PDFs por vez com total segurança.',
  keywords:
    'unir pdf, merge pdf, combinar pdf, juntar pdf online, unir pdf grátis, mesclar pdf',
  openGraph: {
    title: 'Unir PDF Online Grátis | PDF Brasil',
    description:
      'Ferramenta gratuita para unir PDFs. Rápida, segura e sem cadastro.',
    type: 'website',
    locale: 'pt_BR',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'Unir PDF Online Grátis | PDF Brasil',
    description:
      'Ferramenta gratuita para unir PDFs. Rápida, segura e sem cadastro.',
  },
  robots: {
    index: true,
    follow: true,
  },
};

/**
 * Merge PDF Page Component
 *
 * Responsive container layout:
 * - Mobile: Full width with padding
 * - Desktop: Centered with max-width container
 *
 * @returns Merge PDF tool page
 */
export default function MergePdfPage() {
  return (
    <div className="container mx-auto px-4 py-6 sm:py-8 lg:py-12">
      {/* Hero Section */}
      <div className="text-center mb-12 space-y-4">
        <h1 className="text-4xl md:text-5xl font-bold tracking-tight">
          Unir PDF Online - Grátis e Seguro
        </h1>
        <p className="text-lg md:text-xl text-muted-foreground max-w-3xl mx-auto">
          Combine múltiplos arquivos PDF em um único documento. Rápido, gratuito
          e sem necessidade de cadastro.
        </p>
      </div>

      {/* Ferramenta */}
      <MergePdfTool />

      {/* Conteúdo SEO */}
      <SeoContent />
    </div>
  );
}

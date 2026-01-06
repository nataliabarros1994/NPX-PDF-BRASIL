import type { Metadata } from 'next';
import { Inter } from 'next/font/google';
import './globals.css';
import { Toaster } from '@/components/ui/toaster';
import { Providers } from './providers';

const inter = Inter({ subsets: ['latin'] });

export const metadata: Metadata = {
  title: {
    template: '%s | PDF Brasil',
    default: 'PDF Brasil - Ferramentas PDF Grátis Online',
  },
  description:
    'Junte, divida, comprima e converta seus arquivos PDF gratuitamente. Ferramentas PDF online simples, rápidas e seguras.',
  keywords: [
    'PDF',
    'juntar PDF',
    'dividir PDF',
    'comprimir PDF',
    'converter PDF',
    'PDF grátis',
    'ferramentas PDF',
    'PDF online',
  ],
  authors: [{ name: 'PDF Brasil' }],
  creator: 'PDF Brasil',
  openGraph: {
    type: 'website',
    locale: 'pt_BR',
    url: 'https://pdfbrasil.com.br',
    siteName: 'PDF Brasil',
    title: 'PDF Brasil - Ferramentas PDF Grátis Online',
    description:
      'Junte, divida, comprima e converta seus arquivos PDF gratuitamente. Ferramentas PDF online simples, rápidas e seguras.',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'PDF Brasil - Ferramentas PDF Grátis Online',
    description:
      'Junte, divida, comprima e converta seus arquivos PDF gratuitamente.',
  },
  robots: {
    index: true,
    follow: true,
  },
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="pt-BR">
      <body className={inter.className}>
        <Providers>
          <div className="flex min-h-screen flex-col">{children}</div>
          <Toaster />
        </Providers>
      </body>
    </html>
  );
}

import Link from 'next/link';
import { FileText } from 'lucide-react';

/**
 * Footer link interface
 */
interface FooterLink {
  /** Display text */
  name: string;
  /** URL path */
  href: string;
}

/**
 * PDF tools links for footer navigation
 */
const tools: FooterLink[] = [
  { name: 'Juntar PDF', href: '/juntar-pdf' },
  { name: 'Dividir PDF', href: '/dividir-pdf' },
  { name: 'Comprimir PDF', href: '/comprimir-pdf' },
  { name: 'PDF para JPG', href: '/pdf-para-jpg' },
  { name: 'JPG para PDF', href: '/jpg-para-pdf' },
  { name: 'Rotacionar PDF', href: '/rotacionar-pdf' },
];

/**
 * Company information links
 */
const company: FooterLink[] = [
  { name: 'Sobre', href: '/sobre' },
  { name: 'Preços', href: '/precos' },
  { name: 'Contato', href: '/contato' },
];

/**
 * Legal pages links
 */
const legal: FooterLink[] = [
  { name: 'Termos de Uso', href: '/termos' },
  { name: 'Política de Privacidade', href: '/privacidade' },
];

/**
 * Footer Component
 *
 * Site-wide footer with navigation links organized by category.
 *
 * Sections:
 * - Brand: Logo and tagline
 * - Tools: Links to all PDF tools
 * - Company: About, Pricing, Contact
 * - Legal: Terms, Privacy Policy
 *
 * Responsive layout:
 * - Mobile: 2-column grid
 * - Desktop (md+): 4-column grid
 *
 * @returns Footer component with link sections
 */
export function Footer() {
  const currentYear = new Date().getFullYear();

  return (
    <footer className="border-t border-border bg-surface">
      <div className="mx-auto max-w-7xl px-4 py-12 sm:px-6 lg:px-8">
        <div className="grid grid-cols-2 gap-8 md:grid-cols-4">
          {/* Brand */}
          <div className="col-span-2 md:col-span-1">
            <Link href="/" className="flex items-center gap-2">
              <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary">
                <FileText className="h-5 w-5 text-white" />
              </div>
              <span className="text-xl font-bold text-foreground">PDF Brasil</span>
            </Link>
            <p className="mt-4 text-sm text-muted-foreground">
              Ferramentas PDF grátis online. Simples, rápido e seguro.
            </p>
          </div>

          {/* Tools */}
          <div>
            <h3 className="text-sm font-semibold text-foreground">Ferramentas</h3>
            <ul className="mt-4 space-y-2">
              {tools.map((item) => (
                <li key={item.name}>
                  <Link
                    href={item.href}
                    className="text-sm text-muted-foreground transition-colors hover:text-foreground"
                  >
                    {item.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Company */}
          <div>
            <h3 className="text-sm font-semibold text-foreground">Empresa</h3>
            <ul className="mt-4 space-y-2">
              {company.map((item) => (
                <li key={item.name}>
                  <Link
                    href={item.href}
                    className="text-sm text-muted-foreground transition-colors hover:text-foreground"
                  >
                    {item.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>

          {/* Legal */}
          <div>
            <h3 className="text-sm font-semibold text-foreground">Legal</h3>
            <ul className="mt-4 space-y-2">
              {legal.map((item) => (
                <li key={item.name}>
                  <Link
                    href={item.href}
                    className="text-sm text-muted-foreground transition-colors hover:text-foreground"
                  >
                    {item.name}
                  </Link>
                </li>
              ))}
            </ul>
          </div>
        </div>

        {/* Bottom */}
        <div className="mt-12 border-t border-border pt-8">
          <p className="text-center text-sm text-muted-foreground">
            &copy; {currentYear} PDF Brasil. Todos os direitos reservados.
          </p>
        </div>
      </div>
    </footer>
  );
}

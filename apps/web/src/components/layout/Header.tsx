'use client';

import Link from 'next/link';
import { useState } from 'react';
import { Menu, X, FileText } from 'lucide-react';
import { cn } from '@/lib/utils';

/**
 * Navigation item interface
 */
interface NavItem {
  /** Display text for the link */
  name: string;
  /** URL path */
  href: string;
}

/**
 * Main navigation links
 */
const navigation: NavItem[] = [
  { name: 'Ferramentas', href: '/#tools' },
  { name: 'Preços', href: '/precos' },
  { name: 'Sobre', href: '/sobre' },
];

/**
 * Header Component
 *
 * Sticky navigation header with responsive mobile menu.
 *
 * Features:
 * - Logo with brand name
 * - Desktop navigation links (hidden on mobile)
 * - Login/Register CTA buttons
 * - Hamburger menu for mobile with slide-down panel
 * - Sticky positioning with blur backdrop
 *
 * Responsive behavior:
 * - Mobile: Hamburger menu, full-width nav panel
 * - Desktop (md+): Horizontal navigation bar
 *
 * @returns Header component with navigation
 */
export function Header() {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  return (
    <header className="sticky top-0 z-50 w-full border-b border-border bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
      <nav className="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
        {/* Logo */}
        <Link href="/" className="flex items-center gap-2">
          <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-primary">
            <FileText className="h-5 w-5 text-white" />
          </div>
          <span className="text-xl font-bold text-foreground">PDF Brasil</span>
        </Link>

        {/* Desktop navigation */}
        <div className="hidden md:flex md:items-center md:gap-8">
          {navigation.map((item) => (
            <Link
              key={item.name}
              href={item.href}
              className="text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
            >
              {item.name}
            </Link>
          ))}
        </div>

        {/* Desktop CTA */}
        <div className="hidden md:flex md:items-center md:gap-4">
          <Link
            href="/login"
            className="text-sm font-medium text-muted-foreground transition-colors hover:text-foreground"
          >
            Entrar
          </Link>
          <Link
            href="/registro"
            className="rounded-lg bg-primary px-4 py-2 text-sm font-medium text-white transition-colors hover:bg-primary/90"
          >
            Começar Grátis
          </Link>
        </div>

        {/* Mobile menu button */}
        <button
          type="button"
          className="md:hidden"
          onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
        >
          <span className="sr-only">Abrir menu</span>
          {mobileMenuOpen ? (
            <X className="h-6 w-6 text-foreground" />
          ) : (
            <Menu className="h-6 w-6 text-foreground" />
          )}
        </button>
      </nav>

      {/* Mobile menu */}
      <div
        className={cn(
          'md:hidden',
          mobileMenuOpen ? 'block' : 'hidden'
        )}
      >
        <div className="space-y-1 border-t border-border px-4 pb-4 pt-2">
          {navigation.map((item) => (
            <Link
              key={item.name}
              href={item.href}
              className="block rounded-lg px-3 py-2 text-base font-medium text-muted-foreground hover:bg-surface hover:text-foreground"
              onClick={() => setMobileMenuOpen(false)}
            >
              {item.name}
            </Link>
          ))}
          <div className="mt-4 flex flex-col gap-2 border-t border-border pt-4">
            <Link
              href="/login"
              className="block rounded-lg px-3 py-2 text-center text-base font-medium text-muted-foreground hover:bg-surface hover:text-foreground"
              onClick={() => setMobileMenuOpen(false)}
            >
              Entrar
            </Link>
            <Link
              href="/registro"
              className="block rounded-lg bg-primary px-3 py-2 text-center text-base font-medium text-white hover:bg-primary/90"
              onClick={() => setMobileMenuOpen(false)}
            >
              Começar Grátis
            </Link>
          </div>
        </div>
      </div>
    </header>
  );
}

import Link from 'next/link';
import { ArrowRight, Shield, Zap, Clock } from 'lucide-react';

/**
 * Hero Section Component
 *
 * Main landing section displayed at the top of the homepage.
 * Features:
 * - Headline with value proposition
 * - Call-to-action buttons
 * - Trust badges (security, speed, no installation)
 * - Decorative gradient background elements
 *
 * @returns Hero section with responsive layout (mobile-first)
 */
export function Hero() {
  return (
    <section className="relative overflow-hidden bg-gradient-to-b from-primary/5 to-background py-20 sm:py-32">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <div className="text-center">
          {/* Badge */}
          <div className="mb-6 inline-flex items-center gap-2 rounded-full bg-primary/10 px-4 py-2 text-sm font-medium text-primary">
            <Zap className="h-4 w-4" />
            100% Grátis • Sem Cadastro
          </div>

          {/* Headline */}
          <h1 className="mx-auto max-w-4xl text-4xl font-bold tracking-tight text-foreground sm:text-5xl lg:text-6xl">
            Ferramentas PDF{' '}
            <span className="text-primary">Grátis</span> Online
          </h1>

          {/* Subheadline */}
          <p className="mx-auto mt-6 max-w-2xl text-lg text-muted-foreground sm:text-xl">
            Junte, divida, comprima e converta seus arquivos PDF em segundos.
            Simples, rápido e seguro — direto no seu navegador.
          </p>

          {/* CTA Buttons */}
          <div className="mt-10 flex flex-col items-center justify-center gap-4 sm:flex-row">
            <Link
              href="#tools"
              className="inline-flex items-center gap-2 rounded-lg bg-primary px-8 py-4 text-lg font-semibold text-white transition-colors hover:bg-primary/90"
            >
              Comece Agora - É Grátis
              <ArrowRight className="h-5 w-5" />
            </Link>
            <Link
              href="/precos"
              className="inline-flex items-center gap-2 rounded-lg border border-border bg-background px-8 py-4 text-lg font-semibold text-foreground transition-colors hover:bg-surface"
            >
              Ver Planos Premium
            </Link>
          </div>

          {/* Trust badges */}
          <div className="mt-12 flex flex-wrap items-center justify-center gap-8 text-sm text-muted-foreground">
            <div className="flex items-center gap-2">
              <Shield className="h-5 w-5 text-success" />
              <span>Seus arquivos são seguros</span>
            </div>
            <div className="flex items-center gap-2">
              <Clock className="h-5 w-5 text-success" />
              <span>Processamento instantâneo</span>
            </div>
            <div className="flex items-center gap-2">
              <Zap className="h-5 w-5 text-success" />
              <span>Sem instalação necessária</span>
            </div>
          </div>
        </div>
      </div>

      {/* Decorative background elements */}
      <div className="absolute -top-40 right-0 -z-10 h-[500px] w-[500px] rounded-full bg-primary/5 blur-3xl" />
      <div className="absolute -bottom-40 left-0 -z-10 h-[500px] w-[500px] rounded-full bg-primary/5 blur-3xl" />
    </section>
  );
}

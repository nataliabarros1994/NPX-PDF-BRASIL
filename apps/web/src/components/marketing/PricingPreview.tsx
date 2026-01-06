import Link from 'next/link';
import { Check, X } from 'lucide-react';

/**
 * Plan feature interface
 */
interface PlanFeature {
  /** Feature description text */
  text: string;
  /** Whether this feature is included in the plan */
  included: boolean;
}

/**
 * Pricing plan interface
 */
interface Plan {
  /** Plan name (Free, Premium) */
  name: string;
  /** Display price */
  price: string;
  /** Billing period */
  period: string;
  /** Short description */
  description: string;
  /** List of features */
  features: PlanFeature[];
  /** Call-to-action button text */
  cta: string;
  /** Link destination */
  href: string;
  /** Whether this plan should be visually highlighted */
  highlighted: boolean;
}

/**
 * Pricing plans configuration
 * As defined in CLAUDE.md pricing structure
 */
const plans: Plan[] = [
  {
    name: 'Grátis',
    price: 'R$ 0',
    period: 'para sempre',
    description: 'Perfeito para uso ocasional',
    features: [
      { text: 'Até 3 arquivos por operação', included: true },
      { text: 'Arquivos até 15MB', included: true },
      { text: '5 operações por dia', included: true },
      { text: 'Marca d\'água no resultado', included: true },
      { text: 'OCR para PDFs escaneados', included: false },
      { text: 'Processamento prioritário', included: false },
    ],
    cta: 'Começar Grátis',
    href: '/#tools',
    highlighted: false,
  },
  {
    name: 'Premium',
    price: 'R$ 9,90',
    period: '/mês',
    description: 'Para uso profissional intenso',
    features: [
      { text: 'Até 50 arquivos por operação', included: true },
      { text: 'Arquivos até 100MB', included: true },
      { text: 'Operações ilimitadas', included: true },
      { text: 'Sem marca d\'água', included: true },
      { text: 'OCR para PDFs escaneados', included: true },
      { text: 'Processamento prioritário', included: true },
    ],
    cta: 'Assinar Premium',
    href: '/registro?plan=premium',
    highlighted: true,
  },
];

/**
 * Pricing Preview Component
 *
 * Displays pricing plans comparison on the landing page.
 * Shows Free vs Premium plans with feature comparison.
 *
 * Features:
 * - Side-by-side plan comparison
 * - Highlighted "Most Popular" badge on Premium
 * - Feature checklist with included/excluded indicators
 * - Annual discount information
 *
 * Responsive breakpoints:
 * - Mobile: Stacked cards (1 column)
 * - Desktop (lg): Side-by-side cards (2 columns)
 *
 * @returns Pricing section with plan cards
 */
export function PricingPreview() {
  return (
    <section className="bg-surface py-16 sm:py-20 lg:py-32">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        {/* Section header */}
        <div className="text-center">
          <h2 className="text-3xl font-bold tracking-tight text-foreground sm:text-4xl">
            Planos Simples e Transparentes
          </h2>
          <p className="mx-auto mt-4 max-w-2xl text-lg text-muted-foreground">
            Comece grátis, faça upgrade quando precisar de mais.
          </p>
        </div>

        {/* Pricing cards */}
        <div className="mt-16 grid gap-8 lg:grid-cols-2 lg:gap-12">
          {plans.map((plan) => (
            <div
              key={plan.name}
              className={`relative rounded-2xl border p-8 ${
                plan.highlighted
                  ? 'border-primary bg-background shadow-xl'
                  : 'border-border bg-background'
              }`}
            >
              {/* Popular badge */}
              {plan.highlighted && (
                <div className="absolute -top-4 left-1/2 -translate-x-1/2 rounded-full bg-primary px-4 py-1 text-sm font-medium text-white">
                  Mais Popular
                </div>
              )}

              {/* Plan header */}
              <div className="text-center">
                <h3 className="text-lg font-semibold text-foreground">
                  {plan.name}
                </h3>
                <div className="mt-4 flex items-baseline justify-center gap-1">
                  <span className="text-4xl font-bold text-foreground">
                    {plan.price}
                  </span>
                  <span className="text-muted-foreground">{plan.period}</span>
                </div>
                <p className="mt-2 text-sm text-muted-foreground">
                  {plan.description}
                </p>
              </div>

              {/* Features */}
              <ul className="mt-8 space-y-4">
                {plan.features.map((feature) => (
                  <li key={feature.text} className="flex items-start gap-3">
                    {feature.included ? (
                      <Check className="h-5 w-5 flex-shrink-0 text-success" />
                    ) : (
                      <X className="h-5 w-5 flex-shrink-0 text-muted-foreground" />
                    )}
                    <span
                      className={
                        feature.included
                          ? 'text-foreground'
                          : 'text-muted-foreground'
                      }
                    >
                      {feature.text}
                    </span>
                  </li>
                ))}
              </ul>

              {/* CTA */}
              <Link
                href={plan.href}
                className={`mt-8 block w-full rounded-lg py-3 text-center font-semibold transition-colors ${
                  plan.highlighted
                    ? 'bg-primary text-white hover:bg-primary/90'
                    : 'border border-border bg-background text-foreground hover:bg-surface'
                }`}
              >
                {plan.cta}
              </Link>
            </div>
          ))}
        </div>

        {/* Annual discount note */}
        <p className="mt-8 text-center text-sm text-muted-foreground">
          Economize 33% com o plano anual: R$ 79,90/ano
        </p>
      </div>
    </section>
  );
}

'use client';

import { useState, useEffect } from 'react';
import Link from 'next/link';
import { FileText, Check, CreditCard, Calendar, AlertCircle, Loader2, LogOut } from 'lucide-react';
import { useAuth } from '@/hooks';
import { api, Subscription } from '@/lib/api';

/**
 * Subscription Page Component
 *
 * Manages user subscription and billing for premium features.
 *
 * Features:
 * - Current subscription status display
 * - Plan comparison (Free vs Premium)
 * - Monthly/Yearly billing toggle with discount badge
 * - ASAAS payment integration (PIX, Credit Card, Boleto)
 * - Subscription cancellation handling
 *
 * Pricing (as defined in CLAUDE.md):
 * - Monthly: R$ 9,90/month
 * - Yearly: R$ 79,90/year (33% discount)
 *
 * Responsive layout:
 * - Mobile: Single column, stacked cards
 * - Desktop (md+): 2-column plan comparison
 *
 * @returns Subscription management page
 */
export default function SubscriptionPage() {
  const { user, logout, isLoading: authLoading } = useAuth();
  const [subscription, setSubscription] = useState<Subscription | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [isProcessing, setIsProcessing] = useState(false);
  const [selectedPlan, setSelectedPlan] = useState<'monthly' | 'yearly'>('monthly');

  useEffect(() => {
    const fetchSubscription = async () => {
      setIsLoading(true);
      const response = await api.getSubscription();
      if (response.success && response.data) {
        setSubscription(response.data);
      }
      setIsLoading(false);
    };
    fetchSubscription();
  }, []);

  const handleSubscribe = async () => {
    setIsProcessing(true);
    const response = await api.createCheckout('premium', selectedPlan);
    setIsProcessing(false);

    if (response.success && response.data?.checkoutUrl) {
      window.location.href = response.data.checkoutUrl;
    }
  };

  const handleCancelSubscription = async () => {
    if (!confirm('Tem certeza que deseja cancelar sua assinatura? Você ainda terá acesso até o fim do período atual.')) {
      return;
    }

    setIsProcessing(true);
    const response = await api.cancelSubscription();
    setIsProcessing(false);

    if (response.success) {
      setSubscription(prev => prev ? { ...prev, cancelAtPeriodEnd: true } : null);
    }
  };

  const handleLogout = async () => {
    await logout();
  };

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: 'long',
      year: 'numeric',
    });
  };

  if (authLoading || isLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <Loader2 className="w-8 h-8 animate-spin text-blue-600" />
      </div>
    );
  }

  const isPremium = subscription?.plan === 'premium' && subscription?.status === 'active';

  return (
    <div className="min-h-screen bg-gray-50">
      <header className="bg-white shadow-sm">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-4">
          <div className="flex items-center justify-between">
            <Link href="/" className="flex items-center gap-2">
              <FileText className="w-8 h-8 text-blue-600" />
              <span className="text-xl font-bold text-gray-900">PDF Brasil</span>
            </Link>
            <nav className="flex items-center gap-4">
              <Link href="/account" className="text-gray-600 hover:text-gray-900">
                Minha Conta
              </Link>
              <Link href="/subscription" className="text-blue-600 font-medium">
                Assinatura
              </Link>
              <button
                onClick={handleLogout}
                className="flex items-center gap-1 text-gray-600 hover:text-gray-900"
              >
                <LogOut className="w-4 h-4" />
                Sair
              </button>
            </nav>
          </div>
        </div>
      </header>

      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <h1 className="text-2xl font-bold text-gray-900 mb-8">Assinatura</h1>

        {isPremium && subscription && (
          <div className="bg-white rounded-lg shadow p-6 mb-8">
            <div className="flex items-start justify-between">
              <div>
                <div className="flex items-center gap-2 mb-2">
                  <span className="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-800">
                    Premium
                  </span>
                  {subscription.cancelAtPeriodEnd && (
                    <span className="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-amber-100 text-amber-800">
                      Cancelamento agendado
                    </span>
                  )}
                </div>
                <h2 className="text-lg font-semibold text-gray-900">Você é um assinante Premium</h2>
                <p className="text-gray-600 mt-1">
                  Aproveite todos os recursos ilimitados do PDF Brasil.
                </p>
              </div>
              <div className="text-right">
                <p className="text-2xl font-bold text-gray-900">
                  R$ {(subscription.amount / 100).toFixed(2).replace('.', ',')}
                  <span className="text-sm font-normal text-gray-500">
                    /{subscription.billingType === 'monthly' ? 'mês' : 'ano'}
                  </span>
                </p>
              </div>
            </div>

            <div className="mt-6 pt-6 border-t border-gray-200">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div className="flex items-center gap-2 text-sm">
                  <Calendar className="w-4 h-4 text-gray-400" />
                  <span className="text-gray-600">
                    {subscription.cancelAtPeriodEnd ? 'Acesso até: ' : 'Próxima cobrança: '}
                    {formatDate(subscription.currentPeriodEnd)}
                  </span>
                </div>
                <div className="flex items-center gap-2 text-sm">
                  <CreditCard className="w-4 h-4 text-gray-400" />
                  <span className="text-gray-600">
                    Cobrança {subscription.billingType === 'monthly' ? 'mensal' : 'anual'}
                  </span>
                </div>
              </div>

              {!subscription.cancelAtPeriodEnd && (
                <button
                  onClick={handleCancelSubscription}
                  disabled={isProcessing}
                  className="mt-4 text-sm text-red-600 hover:text-red-700"
                >
                  Cancelar assinatura
                </button>
              )}
            </div>
          </div>
        )}

        <div className="mb-8">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            {isPremium ? 'Alterar plano' : 'Escolha seu plano'}
          </h2>

          {!isPremium && (
            <div className="flex items-center justify-center gap-4 mb-6">
              <button
                onClick={() => setSelectedPlan('monthly')}
                className={`px-4 py-2 rounded-lg font-medium ${
                  selectedPlan === 'monthly' ? 'bg-blue-600 text-white' : 'bg-gray-100 text-gray-700'
                }`}
              >
                Mensal
              </button>
              <button
                onClick={() => setSelectedPlan('yearly')}
                className={`px-4 py-2 rounded-lg font-medium ${
                  selectedPlan === 'yearly' ? 'bg-blue-600 text-white' : 'bg-gray-100 text-gray-700'
                }`}
              >
                Anual
                <span className="ml-2 text-xs bg-green-500 text-white px-2 py-0.5 rounded-full">
                  -33%
                </span>
              </button>
            </div>
          )}

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
            <div className={`bg-white rounded-lg shadow p-6 ${!isPremium && user?.plan === 'free' ? 'ring-2 ring-blue-500' : ''}`}>
              <h3 className="text-xl font-bold text-gray-900">Gratuito</h3>
              <p className="text-gray-600 mt-1">Para uso ocasional</p>
              <p className="mt-4">
                <span className="text-4xl font-bold text-gray-900">R$ 0</span>
                <span className="text-gray-500">/mês</span>
              </p>
              <ul className="mt-6 space-y-3">
                {[
                  '5 operações por dia',
                  'Arquivos até 15MB',
                  '6 ferramentas básicas',
                  'Marca d\'água no resultado',
                  'Suporte por email',
                ].map((feature, i) => (
                  <li key={i} className="flex items-center gap-2 text-sm text-gray-600">
                    <Check className="w-4 h-4 text-gray-400" />
                    {feature}
                  </li>
                ))}
              </ul>
              {user?.plan === 'free' && !isPremium && (
                <div className="mt-6">
                  <span className="block w-full text-center py-2 px-4 border border-gray-300 rounded-lg text-gray-500 bg-gray-50">
                    Plano atual
                  </span>
                </div>
              )}
            </div>

            <div className={`bg-white rounded-lg shadow p-6 relative ${isPremium ? 'ring-2 ring-blue-500' : ''}`}>
              {!isPremium && (
                <div className="absolute top-0 right-0 bg-blue-600 text-white text-xs font-medium px-3 py-1 rounded-bl-lg rounded-tr-lg">
                  Mais popular
                </div>
              )}
              <h3 className="text-xl font-bold text-gray-900">Premium</h3>
              <p className="text-gray-600 mt-1">Para uso profissional</p>
              <p className="mt-4">
                <span className="text-4xl font-bold text-gray-900">
                  R$ {selectedPlan === 'monthly' ? '9,90' : '79,90'}
                </span>
                <span className="text-gray-500">/{selectedPlan === 'monthly' ? 'mês' : 'ano'}</span>
              </p>
              {selectedPlan === 'yearly' && (
                <p className="text-sm text-green-600 mt-1">
                  Equivale a R$ 6,66/mês
                </p>
              )}
              <ul className="mt-6 space-y-3">
                {[
                  'Operações ilimitadas',
                  'Arquivos até 100MB',
                  'Todas as 25 ferramentas',
                  'Sem marca d\'água',
                  'OCR para PDFs escaneados',
                  'Prioridade na fila',
                  'Suporte prioritário',
                ].map((feature, i) => (
                  <li key={i} className="flex items-center gap-2 text-sm text-gray-600">
                    <Check className="w-4 h-4 text-blue-500" />
                    {feature}
                  </li>
                ))}
              </ul>
              {isPremium ? (
                <div className="mt-6">
                  <span className="block w-full text-center py-2 px-4 border border-blue-300 rounded-lg text-blue-600 bg-blue-50">
                    Plano atual
                  </span>
                </div>
              ) : (
                <button
                  onClick={handleSubscribe}
                  disabled={isProcessing}
                  className="mt-6 w-full py-2 px-4 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 disabled:opacity-50"
                >
                  {isProcessing ? (
                    <>
                      <Loader2 className="w-4 h-4 mr-2 inline animate-spin" />
                      Processando...
                    </>
                  ) : (
                    'Assinar agora'
                  )}
                </button>
              )}
            </div>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <h3 className="font-semibold text-gray-900 mb-4">Formas de pagamento</h3>
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-lg">
              <div className="w-10 h-10 bg-green-100 rounded-full flex items-center justify-center">
                <span className="text-green-600 font-bold text-sm">PIX</span>
              </div>
              <div>
                <p className="font-medium text-gray-900">PIX</p>
                <p className="text-xs text-gray-500">Aprovação instantânea</p>
              </div>
            </div>
            <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-lg">
              <div className="w-10 h-10 bg-blue-100 rounded-full flex items-center justify-center">
                <CreditCard className="w-5 h-5 text-blue-600" />
              </div>
              <div>
                <p className="font-medium text-gray-900">Cartão de crédito</p>
                <p className="text-xs text-gray-500">Visa, Master, Elo</p>
              </div>
            </div>
            <div className="flex items-center gap-3 p-3 bg-gray-50 rounded-lg">
              <div className="w-10 h-10 bg-orange-100 rounded-full flex items-center justify-center">
                <span className="text-orange-600 font-bold text-xs">BOL</span>
              </div>
              <div>
                <p className="font-medium text-gray-900">Boleto</p>
                <p className="text-xs text-gray-500">Até 3 dias úteis</p>
              </div>
            </div>
          </div>

          <div className="mt-4 p-3 bg-blue-50 border border-blue-200 rounded-lg flex items-start gap-2">
            <AlertCircle className="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5" />
            <p className="text-sm text-blue-800">
              Pagamentos processados com segurança pela ASAAS. Seus dados financeiros nunca são armazenados em nossos servidores.
            </p>
          </div>
        </div>
      </main>
    </div>
  );
}

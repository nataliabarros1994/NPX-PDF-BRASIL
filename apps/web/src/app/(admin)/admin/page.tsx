'use client';

import { useState, useEffect } from 'react';
import {
  Users,
  CreditCard,
  TrendingUp,
  Activity,
  ArrowUp,
  ArrowDown,
  Loader2,
} from 'lucide-react';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  BarChart,
  Bar,
} from 'recharts';
import { api } from '@/lib/api';

interface MetricsOverview {
  mrr: number;
  mrrChange: number;
  activeUsers: number;
  activeUsersChange: number;
  premiumUsers: number;
  premiumUsersChange: number;
  conversionRate: number;
  conversionRateChange: number;
  dailySignups: number;
  dailyRevenue: number;
  revenueHistory: { date: string; revenue: number }[];
  signupsHistory: { date: string; signups: number }[];
}

// Mock data until backend is ready
const mockMetrics: MetricsOverview = {
  mrr: 4970,
  mrrChange: 12.5,
  activeUsers: 847,
  activeUsersChange: 8.2,
  premiumUsers: 52,
  premiumUsersChange: 15.3,
  conversionRate: 6.1,
  conversionRateChange: 0.8,
  dailySignups: 23,
  dailyRevenue: 198,
  revenueHistory: [
    { date: '01/12', revenue: 3200 },
    { date: '08/12', revenue: 3800 },
    { date: '15/12', revenue: 4200 },
    { date: '22/12', revenue: 4600 },
    { date: '27/12', revenue: 4970 },
  ],
  signupsHistory: [
    { date: 'Seg', signups: 18 },
    { date: 'Ter', signups: 24 },
    { date: 'Qua', signups: 21 },
    { date: 'Qui', signups: 28 },
    { date: 'Sex', signups: 32 },
    { date: 'Sáb', signups: 15 },
    { date: 'Dom', signups: 23 },
  ],
};

function KPICard({
  title,
  value,
  change,
  icon: Icon,
  format = 'number',
}: {
  title: string;
  value: number;
  change: number;
  icon: React.ElementType;
  format?: 'number' | 'currency' | 'percent';
}) {
  const formatValue = (val: number) => {
    switch (format) {
      case 'currency':
        return `R$ ${val.toLocaleString('pt-BR', { minimumFractionDigits: 2 })}`;
      case 'percent':
        return `${val.toFixed(1)}%`;
      default:
        return val.toLocaleString('pt-BR');
    }
  };

  const isPositive = change >= 0;

  return (
    <div className="bg-white rounded-lg shadow p-6">
      <div className="flex items-center justify-between">
        <div>
          <p className="text-sm font-medium text-gray-500">{title}</p>
          <p className="mt-1 text-3xl font-bold text-gray-900">{formatValue(value)}</p>
        </div>
        <div className="p-3 bg-blue-100 rounded-full">
          <Icon className="w-6 h-6 text-blue-600" />
        </div>
      </div>
      <div className="mt-4 flex items-center">
        {isPositive ? (
          <ArrowUp className="w-4 h-4 text-green-500" />
        ) : (
          <ArrowDown className="w-4 h-4 text-red-500" />
        )}
        <span className={`text-sm font-medium ${isPositive ? 'text-green-600' : 'text-red-600'}`}>
          {isPositive ? '+' : ''}{change.toFixed(1)}%
        </span>
        <span className="ml-2 text-sm text-gray-500">vs. mês anterior</span>
      </div>
    </div>
  );
}

export default function AdminDashboard() {
  const [metrics, setMetrics] = useState<MetricsOverview | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  useEffect(() => {
    // TODO: Replace with actual API call when backend is ready
    // const fetchMetrics = async () => {
    //   const response = await api.getAdminMetricsOverview();
    //   if (response.success && response.data) {
    //     setMetrics(response.data);
    //   }
    //   setIsLoading(false);
    // };
    // fetchMetrics();

    // Mock delay
    setTimeout(() => {
      setMetrics(mockMetrics);
      setIsLoading(false);
    }, 500);
  }, []);

  if (isLoading || !metrics) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-blue-600" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Visão Geral</h1>
        <p className="text-gray-500">Métricas do negócio em tempo real</p>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6">
        <KPICard
          title="MRR"
          value={metrics.mrr}
          change={metrics.mrrChange}
          icon={TrendingUp}
          format="currency"
        />
        <KPICard
          title="Usuários Ativos"
          value={metrics.activeUsers}
          change={metrics.activeUsersChange}
          icon={Users}
        />
        <KPICard
          title="Usuários Premium"
          value={metrics.premiumUsers}
          change={metrics.premiumUsersChange}
          icon={CreditCard}
        />
        <KPICard
          title="Taxa de Conversão"
          value={metrics.conversionRate}
          change={metrics.conversionRateChange}
          icon={Activity}
          format="percent"
        />
      </div>

      {/* Charts */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Revenue Chart */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Evolução do MRR</h2>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={metrics.revenueHistory}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                <YAxis
                  tick={{ fontSize: 12 }}
                  tickFormatter={(value) => `R$${value}`}
                />
                <Tooltip
                  formatter={(value) => [`R$ ${(value as number).toLocaleString('pt-BR')}`, 'Receita']}
                />
                <Area
                  type="monotone"
                  dataKey="revenue"
                  stroke="#2563eb"
                  fill="#3b82f6"
                  fillOpacity={0.2}
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Signups Chart */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Cadastros (últimos 7 dias)</h2>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={metrics.signupsHistory}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                <YAxis tick={{ fontSize: 12 }} />
                <Tooltip
                  formatter={(value) => [value, 'Cadastros']}
                />
                <Bar dataKey="signups" fill="#2563eb" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>

      {/* Quick Stats */}
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-white rounded-lg shadow p-6">
          <h3 className="text-sm font-medium text-gray-500">Cadastros Hoje</h3>
          <p className="mt-2 text-3xl font-bold text-gray-900">{metrics.dailySignups}</p>
        </div>
        <div className="bg-white rounded-lg shadow p-6">
          <h3 className="text-sm font-medium text-gray-500">Receita Hoje</h3>
          <p className="mt-2 text-3xl font-bold text-gray-900">
            R$ {metrics.dailyRevenue.toLocaleString('pt-BR', { minimumFractionDigits: 2 })}
          </p>
        </div>
        <div className="bg-white rounded-lg shadow p-6">
          <h3 className="text-sm font-medium text-gray-500">ARR Projetado</h3>
          <p className="mt-2 text-3xl font-bold text-gray-900">
            R$ {(metrics.mrr * 12).toLocaleString('pt-BR', { minimumFractionDigits: 2 })}
          </p>
        </div>
      </div>

      {/* Notice */}
      <div className="bg-amber-50 border border-amber-200 rounded-lg p-4">
        <p className="text-sm text-amber-800">
          <strong>Nota:</strong> Os dados exibidos são simulados. As métricas reais serão carregadas quando o backend admin estiver implementado.
        </p>
      </div>
    </div>
  );
}

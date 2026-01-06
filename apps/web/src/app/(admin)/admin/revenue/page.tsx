'use client';

import { useState, useEffect, useMemo } from 'react';
import {
  Download,
  Loader2,
  TrendingUp,
  TrendingDown,
  DollarSign,
  Users,
  Calendar,
} from 'lucide-react';
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
  BarChart,
  Bar,
  Legend,
} from 'recharts';

interface RevenueData {
  mrr: number;
  mrrChange: number;
  arr: number;
  totalRevenue: number;
  avgRevenuePerUser: number;
  churnRate: number;
  churnRateChange: number;
  ltv: number;
  monthlyRevenue: { month: string; revenue: number; newMrr: number; churnedMrr: number }[];
  revenueByPlan: { plan: string; revenue: number; users: number }[];
  revenueByMethod: { method: string; revenue: number; count: number }[];
  topCustomers: { name: string; email: string; totalSpent: number; since: string }[];
}

// Mock data
const mockRevenueData: RevenueData = {
  mrr: 4970,
  mrrChange: 12.5,
  arr: 59640,
  totalRevenue: 15890,
  avgRevenuePerUser: 95.66,
  churnRate: 2.3,
  churnRateChange: -0.5,
  ltv: 416.09,
  monthlyRevenue: [
    { month: 'Jul', revenue: 2100, newMrr: 450, churnedMrr: 100 },
    { month: 'Ago', revenue: 2450, newMrr: 500, churnedMrr: 150 },
    { month: 'Set', revenue: 2800, newMrr: 550, churnedMrr: 200 },
    { month: 'Out', revenue: 3400, newMrr: 800, churnedMrr: 200 },
    { month: 'Nov', revenue: 4200, newMrr: 1000, churnedMrr: 200 },
    { month: 'Dez', revenue: 4970, newMrr: 970, churnedMrr: 200 },
  ],
  revenueByPlan: [
    { plan: 'Mensal', revenue: 2980, users: 30 },
    { plan: 'Anual', revenue: 1990, users: 22 },
  ],
  revenueByMethod: [
    { method: 'PIX', revenue: 3200, count: 42 },
    { method: 'Cartão', revenue: 1500, count: 18 },
    { method: 'Boleto', revenue: 270, count: 4 },
  ],
  topCustomers: [
    { name: 'Empresa ABC Ltda', email: 'financeiro@abc.com.br', totalSpent: 798.00, since: '2024-07-15' },
    { name: 'João Silva', email: 'joao.silva@email.com', totalSpent: 599.40, since: '2024-08-01' },
    { name: 'Advocacia Santos', email: 'adv@santos.com.br', totalSpent: 478.00, since: '2024-09-10' },
    { name: 'Maria Oliveira', email: 'maria.o@email.com', totalSpent: 398.60, since: '2024-10-05' },
    { name: 'Tech Solutions', email: 'contato@techsol.com.br', totalSpent: 319.60, since: '2024-11-01' },
  ],
};

const COLORS = ['#2563eb', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6'];

export default function AdminRevenuePage() {
  const [data, setData] = useState<RevenueData | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [period, setPeriod] = useState<'6m' | '12m' | 'all'>('6m');

  useEffect(() => {
    // TODO: Replace with actual API call
    setTimeout(() => {
      setData(mockRevenueData);
      setIsLoading(false);
    }, 500);
  }, []);

  const formatCurrency = (value: number) => {
    return value.toLocaleString('pt-BR', {
      style: 'currency',
      currency: 'BRL',
    });
  };

  const formatDate = (dateStr: string) => {
    return new Date(dateStr).toLocaleDateString('pt-BR', {
      day: '2-digit',
      month: '2-digit',
      year: 'numeric',
    });
  };

  const handleExportCSV = () => {
    if (!data) return;

    const headers = ['Mês', 'Receita', 'Novo MRR', 'MRR Perdido'];
    const rows = data.monthlyRevenue.map((m) => [
      m.month,
      m.revenue.toFixed(2),
      m.newMrr.toFixed(2),
      m.churnedMrr.toFixed(2),
    ]);
    const csv = [headers, ...rows].map((row) => row.join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `receita-${new Date().toISOString().split('T')[0]}.csv`;
    a.click();
  };

  if (isLoading || !data) {
    return (
      <div className="flex items-center justify-center h-64">
        <Loader2 className="w-8 h-8 animate-spin text-blue-600" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Receita</h1>
          <p className="text-gray-500">Análise financeira e métricas de receita</p>
        </div>
        <div className="flex items-center gap-3">
          <select
            value={period}
            onChange={(e) => setPeriod(e.target.value as typeof period)}
            className="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
          >
            <option value="6m">Últimos 6 meses</option>
            <option value="12m">Últimos 12 meses</option>
            <option value="all">Todo período</option>
          </select>
          <button
            onClick={handleExportCSV}
            className="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 rounded-lg hover:bg-gray-50"
          >
            <Download className="w-4 h-4" />
            Exportar
          </button>
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">MRR</p>
              <p className="text-2xl font-bold text-gray-900">{formatCurrency(data.mrr)}</p>
            </div>
            <div className="p-3 bg-blue-100 rounded-full">
              <DollarSign className="w-6 h-6 text-blue-600" />
            </div>
          </div>
          <div className="mt-2 flex items-center">
            {data.mrrChange >= 0 ? (
              <TrendingUp className="w-4 h-4 text-green-500" />
            ) : (
              <TrendingDown className="w-4 h-4 text-red-500" />
            )}
            <span className={`text-sm ml-1 ${data.mrrChange >= 0 ? 'text-green-600' : 'text-red-600'}`}>
              {data.mrrChange >= 0 ? '+' : ''}{data.mrrChange}%
            </span>
            <span className="text-sm text-gray-500 ml-1">vs. mês anterior</span>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">ARR</p>
              <p className="text-2xl font-bold text-gray-900">{formatCurrency(data.arr)}</p>
            </div>
            <div className="p-3 bg-green-100 rounded-full">
              <Calendar className="w-6 h-6 text-green-600" />
            </div>
          </div>
          <p className="mt-2 text-sm text-gray-500">Receita recorrente anual</p>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">ARPU</p>
              <p className="text-2xl font-bold text-gray-900">{formatCurrency(data.avgRevenuePerUser)}</p>
            </div>
            <div className="p-3 bg-purple-100 rounded-full">
              <Users className="w-6 h-6 text-purple-600" />
            </div>
          </div>
          <p className="mt-2 text-sm text-gray-500">Receita média por usuário</p>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">Churn Rate</p>
              <p className="text-2xl font-bold text-gray-900">{data.churnRate}%</p>
            </div>
            <div className="p-3 bg-amber-100 rounded-full">
              <TrendingDown className="w-6 h-6 text-amber-600" />
            </div>
          </div>
          <div className="mt-2 flex items-center">
            {data.churnRateChange <= 0 ? (
              <TrendingDown className="w-4 h-4 text-green-500" />
            ) : (
              <TrendingUp className="w-4 h-4 text-red-500" />
            )}
            <span className={`text-sm ml-1 ${data.churnRateChange <= 0 ? 'text-green-600' : 'text-red-600'}`}>
              {data.churnRateChange}%
            </span>
            <span className="text-sm text-gray-500 ml-1">vs. mês anterior</span>
          </div>
        </div>
      </div>

      {/* Charts Row 1 */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* MRR Evolution */}
        <div className="lg:col-span-2 bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Evolução do MRR</h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={data.monthlyRevenue}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="month" tick={{ fontSize: 12 }} />
                <YAxis tick={{ fontSize: 12 }} tickFormatter={(v) => `R$${v}`} />
                <Tooltip
                  formatter={(value, name) => {
                    const labels: Record<string, string> = {
                      revenue: 'MRR Total',
                      newMrr: 'Novo MRR',
                      churnedMrr: 'MRR Perdido',
                    };
                    return [formatCurrency(value as number), labels[name as string] || name];
                  }}
                />
                <Legend
                  formatter={(value) => {
                    const labels: Record<string, string> = {
                      revenue: 'MRR Total',
                      newMrr: 'Novo MRR',
                      churnedMrr: 'MRR Perdido',
                    };
                    return labels[value] || value;
                  }}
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

        {/* Revenue by Plan */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Receita por Plano</h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={data.revenueByPlan}
                  cx="50%"
                  cy="50%"
                  innerRadius={60}
                  outerRadius={100}
                  paddingAngle={5}
                  dataKey="revenue"
                  nameKey="plan"
                  label={({ name, percent }) => `${name} (${((percent || 0) * 100).toFixed(0)}%)`}
                >
                  {data.revenueByPlan.map((_, index) => (
                    <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip formatter={(value) => formatCurrency(value as number)} />
              </PieChart>
            </ResponsiveContainer>
          </div>
          <div className="mt-4 space-y-2">
            {data.revenueByPlan.map((item, index) => (
              <div key={item.plan} className="flex items-center justify-between text-sm">
                <div className="flex items-center gap-2">
                  <div
                    className="w-3 h-3 rounded-full"
                    style={{ backgroundColor: COLORS[index] }}
                  />
                  <span className="text-gray-600">{item.plan}</span>
                </div>
                <div className="text-right">
                  <span className="font-medium">{formatCurrency(item.revenue)}</span>
                  <span className="text-gray-500 ml-2">({item.users} usuários)</span>
                </div>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Charts Row 2 */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* MRR Movement */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Movimentação MRR</h2>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data.monthlyRevenue}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="month" tick={{ fontSize: 12 }} />
                <YAxis tick={{ fontSize: 12 }} tickFormatter={(v) => `R$${v}`} />
                <Tooltip formatter={(value) => formatCurrency(value as number)} />
                <Legend
                  formatter={(value) => {
                    const labels: Record<string, string> = {
                      newMrr: 'Novo MRR',
                      churnedMrr: 'MRR Perdido',
                    };
                    return labels[value] || value;
                  }}
                />
                <Bar dataKey="newMrr" fill="#10b981" radius={[4, 4, 0, 0]} name="newMrr" />
                <Bar dataKey="churnedMrr" fill="#ef4444" radius={[4, 4, 0, 0]} name="churnedMrr" />
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Revenue by Payment Method */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Receita por Método de Pagamento</h2>
          <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data.revenueByMethod} layout="vertical">
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis type="number" tickFormatter={(v) => `R$${v}`} />
                <YAxis type="category" dataKey="method" tick={{ fontSize: 12 }} width={80} />
                <Tooltip
                  formatter={(value, name) => {
                    if (name === 'revenue') return [formatCurrency(value as number), 'Receita'];
                    return [value, 'Transações'];
                  }}
                />
                <Bar dataKey="revenue" fill="#2563eb" radius={[0, 4, 4, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
          <div className="mt-4 grid grid-cols-3 gap-4 text-center">
            {data.revenueByMethod.map((item) => (
              <div key={item.method}>
                <p className="text-sm text-gray-500">{item.method}</p>
                <p className="text-lg font-semibold">{item.count}</p>
                <p className="text-xs text-gray-400">transações</p>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* Top Customers */}
      <div className="bg-white rounded-lg shadow">
        <div className="px-6 py-4 border-b border-gray-200">
          <h2 className="text-lg font-semibold text-gray-900">Top Clientes</h2>
          <p className="text-sm text-gray-500">Clientes com maior valor total</p>
        </div>
        <div className="overflow-x-auto">
          <table className="w-full">
            <thead className="bg-gray-50">
              <tr>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  #
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Cliente
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Total Gasto
                </th>
                <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                  Cliente Desde
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-200">
              {data.topCustomers.map((customer, index) => (
                <tr key={customer.email} className="hover:bg-gray-50">
                  <td className="px-6 py-4 whitespace-nowrap">
                    <span className={`inline-flex items-center justify-center w-6 h-6 rounded-full text-xs font-medium ${
                      index === 0 ? 'bg-yellow-100 text-yellow-800' :
                      index === 1 ? 'bg-gray-100 text-gray-800' :
                      index === 2 ? 'bg-amber-100 text-amber-800' :
                      'bg-gray-50 text-gray-600'
                    }`}>
                      {index + 1}
                    </span>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <div>
                      <p className="text-sm font-medium text-gray-900">{customer.name}</p>
                      <p className="text-sm text-gray-500">{customer.email}</p>
                    </div>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap">
                    <p className="text-sm font-medium text-gray-900">
                      {formatCurrency(customer.totalSpent)}
                    </p>
                  </td>
                  <td className="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                    {formatDate(customer.since)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* LTV Card */}
      <div className="bg-gradient-to-r from-blue-600 to-blue-700 rounded-lg shadow p-6 text-white">
        <div className="flex items-center justify-between">
          <div>
            <p className="text-blue-100">Customer Lifetime Value (LTV)</p>
            <p className="text-4xl font-bold mt-2">{formatCurrency(data.ltv)}</p>
            <p className="text-blue-200 mt-2 text-sm">
              Baseado em ARPU de {formatCurrency(data.avgRevenuePerUser)} e churn de {data.churnRate}%
            </p>
          </div>
          <div className="text-right">
            <p className="text-blue-100">Fórmula</p>
            <p className="text-lg font-mono mt-1">ARPU / Churn Rate</p>
            <p className="text-sm text-blue-200 mt-1">
              {formatCurrency(data.avgRevenuePerUser)} / {data.churnRate}%
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}

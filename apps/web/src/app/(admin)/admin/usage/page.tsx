'use client';

import { useState, useEffect, useMemo } from 'react';
import {
  Download,
  Loader2,
  Activity,
  FileText,
  Clock,
  TrendingUp,
  Server,
  HardDrive,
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
  PieChart,
  Pie,
  Cell,
  Legend,
} from 'recharts';

interface UsageData {
  totalOperations: number;
  operationsChange: number;
  totalFilesProcessed: number;
  totalStorageUsed: number;
  avgProcessingTime: number;
  dailyOperations: { date: string; operations: number; premium: number; free: number }[];
  toolUsage: { tool: string; count: number; percentage: number }[];
  hourlyDistribution: { hour: string; operations: number }[];
  processingStats: {
    success: number;
    failed: number;
    avgTime: number;
    peakHour: string;
  };
  topUsers: { name: string; email: string; operations: number; plan: string }[];
}

// Mock data
const mockUsageData: UsageData = {
  totalOperations: 15847,
  operationsChange: 23.5,
  totalFilesProcessed: 42391,
  totalStorageUsed: 128.5, // GB
  avgProcessingTime: 3.2, // seconds
  dailyOperations: [
    { date: '21/12', operations: 2100, premium: 850, free: 1250 },
    { date: '22/12', operations: 2350, premium: 920, free: 1430 },
    { date: '23/12', operations: 1980, premium: 780, free: 1200 },
    { date: '24/12', operations: 1650, premium: 620, free: 1030 },
    { date: '25/12', operations: 980, premium: 380, free: 600 },
    { date: '26/12', operations: 2450, premium: 980, free: 1470 },
    { date: '27/12', operations: 2780, premium: 1120, free: 1660 },
  ],
  toolUsage: [
    { tool: 'Juntar PDF', count: 4521, percentage: 28.5 },
    { tool: 'Comprimir PDF', count: 3892, percentage: 24.6 },
    { tool: 'PDF para JPG', count: 2156, percentage: 13.6 },
    { tool: 'Dividir PDF', count: 1845, percentage: 11.6 },
    { tool: 'JPG para PDF', count: 1432, percentage: 9.0 },
    { tool: 'Rotacionar PDF', count: 987, percentage: 6.2 },
    { tool: 'Outros', count: 1014, percentage: 6.5 },
  ],
  hourlyDistribution: [
    { hour: '00h', operations: 120 },
    { hour: '02h', operations: 80 },
    { hour: '04h', operations: 45 },
    { hour: '06h', operations: 95 },
    { hour: '08h', operations: 450 },
    { hour: '10h', operations: 890 },
    { hour: '12h', operations: 720 },
    { hour: '14h', operations: 980 },
    { hour: '16h', operations: 1150 },
    { hour: '18h', operations: 850 },
    { hour: '20h', operations: 620 },
    { hour: '22h', operations: 380 },
  ],
  processingStats: {
    success: 98.7,
    failed: 1.3,
    avgTime: 3.2,
    peakHour: '16h',
  },
  topUsers: [
    { name: 'Empresa ABC Ltda', email: 'docs@abc.com.br', operations: 1245, plan: 'premium' },
    { name: 'João Silva', email: 'joao@email.com', operations: 892, plan: 'premium' },
    { name: 'Maria Santos', email: 'maria@email.com', operations: 567, plan: 'free' },
    { name: 'Pedro Oliveira', email: 'pedro@email.com', operations: 445, plan: 'premium' },
    { name: 'Ana Costa', email: 'ana@email.com', operations: 398, plan: 'free' },
  ],
};

const COLORS = ['#2563eb', '#10b981', '#f59e0b', '#ef4444', '#8b5cf6', '#ec4899', '#6b7280'];

export default function AdminUsagePage() {
  const [data, setData] = useState<UsageData | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [period, setPeriod] = useState<'7d' | '30d' | '90d'>('7d');

  useEffect(() => {
    // TODO: Replace with actual API call
    setTimeout(() => {
      setData(mockUsageData);
      setIsLoading(false);
    }, 500);
  }, []);

  const formatNumber = (value: number) => {
    return value.toLocaleString('pt-BR');
  };

  const formatSize = (gb: number) => {
    if (gb >= 1000) {
      return `${(gb / 1000).toFixed(1)} TB`;
    }
    return `${gb.toFixed(1)} GB`;
  };

  const handleExportCSV = () => {
    if (!data) return;

    const headers = ['Ferramenta', 'Operações', 'Percentual'];
    const rows = data.toolUsage.map((t) => [t.tool, t.count, `${t.percentage}%`]);
    const csv = [headers, ...rows].map((row) => row.join(',')).join('\n');
    const blob = new Blob([csv], { type: 'text/csv' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `uso-ferramentas-${new Date().toISOString().split('T')[0]}.csv`;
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
          <h1 className="text-2xl font-bold text-gray-900">Uso</h1>
          <p className="text-gray-500">Métricas de utilização das ferramentas</p>
        </div>
        <div className="flex items-center gap-3">
          <select
            value={period}
            onChange={(e) => setPeriod(e.target.value as typeof period)}
            className="px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500"
          >
            <option value="7d">Últimos 7 dias</option>
            <option value="30d">Últimos 30 dias</option>
            <option value="90d">Últimos 90 dias</option>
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
              <p className="text-sm text-gray-500">Total de Operações</p>
              <p className="text-2xl font-bold text-gray-900">{formatNumber(data.totalOperations)}</p>
            </div>
            <div className="p-3 bg-blue-100 rounded-full">
              <Activity className="w-6 h-6 text-blue-600" />
            </div>
          </div>
          <div className="mt-2 flex items-center">
            <TrendingUp className="w-4 h-4 text-green-500" />
            <span className="text-sm text-green-600 ml-1">+{data.operationsChange}%</span>
            <span className="text-sm text-gray-500 ml-1">vs. período anterior</span>
          </div>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">Arquivos Processados</p>
              <p className="text-2xl font-bold text-gray-900">{formatNumber(data.totalFilesProcessed)}</p>
            </div>
            <div className="p-3 bg-green-100 rounded-full">
              <FileText className="w-6 h-6 text-green-600" />
            </div>
          </div>
          <p className="mt-2 text-sm text-gray-500">Total no período</p>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">Tempo Médio</p>
              <p className="text-2xl font-bold text-gray-900">{data.avgProcessingTime}s</p>
            </div>
            <div className="p-3 bg-amber-100 rounded-full">
              <Clock className="w-6 h-6 text-amber-600" />
            </div>
          </div>
          <p className="mt-2 text-sm text-gray-500">Por operação</p>
        </div>

        <div className="bg-white rounded-lg shadow p-6">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-sm text-gray-500">Armazenamento</p>
              <p className="text-2xl font-bold text-gray-900">{formatSize(data.totalStorageUsed)}</p>
            </div>
            <div className="p-3 bg-purple-100 rounded-full">
              <HardDrive className="w-6 h-6 text-purple-600" />
            </div>
          </div>
          <p className="mt-2 text-sm text-gray-500">Em uso</p>
        </div>
      </div>

      {/* Charts Row 1 */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Daily Operations */}
        <div className="lg:col-span-2 bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Operações Diárias</h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <AreaChart data={data.dailyOperations}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="date" tick={{ fontSize: 12 }} />
                <YAxis tick={{ fontSize: 12 }} />
                <Tooltip />
                <Legend
                  formatter={(value) => {
                    const labels: Record<string, string> = {
                      premium: 'Premium',
                      free: 'Gratuito',
                    };
                    return labels[value] || value;
                  }}
                />
                <Area
                  type="monotone"
                  dataKey="free"
                  stackId="1"
                  stroke="#94a3b8"
                  fill="#e2e8f0"
                  name="free"
                />
                <Area
                  type="monotone"
                  dataKey="premium"
                  stackId="1"
                  stroke="#2563eb"
                  fill="#3b82f6"
                  name="premium"
                />
              </AreaChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Tool Usage Pie */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Uso por Ferramenta</h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <PieChart>
                <Pie
                  data={data.toolUsage}
                  cx="50%"
                  cy="50%"
                  innerRadius={50}
                  outerRadius={90}
                  paddingAngle={2}
                  dataKey="count"
                  nameKey="tool"
                >
                  {data.toolUsage.map((_, index) => (
                    <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                  ))}
                </Pie>
                <Tooltip formatter={(value) => formatNumber(value as number)} />
              </PieChart>
            </ResponsiveContainer>
          </div>
        </div>
      </div>

      {/* Charts Row 2 */}
      <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Tool Usage Bar */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Ranking de Ferramentas</h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data.toolUsage} layout="vertical">
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis type="number" />
                <YAxis type="category" dataKey="tool" tick={{ fontSize: 11 }} width={100} />
                <Tooltip formatter={(value) => formatNumber(value as number)} />
                <Bar dataKey="count" radius={[0, 4, 4, 0]}>
                  {data.toolUsage.map((_, index) => (
                    <Cell key={`cell-${index}`} fill={COLORS[index % COLORS.length]} />
                  ))}
                </Bar>
              </BarChart>
            </ResponsiveContainer>
          </div>
        </div>

        {/* Hourly Distribution */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Distribuição por Hora</h2>
          <div className="h-72">
            <ResponsiveContainer width="100%" height="100%">
              <BarChart data={data.hourlyDistribution}>
                <CartesianGrid strokeDasharray="3 3" stroke="#f0f0f0" />
                <XAxis dataKey="hour" tick={{ fontSize: 11 }} />
                <YAxis tick={{ fontSize: 12 }} />
                <Tooltip formatter={(value) => formatNumber(value as number)} />
                <Bar dataKey="operations" fill="#2563eb" radius={[4, 4, 0, 0]} />
              </BarChart>
            </ResponsiveContainer>
          </div>
          <div className="mt-4 text-center">
            <p className="text-sm text-gray-500">
              Pico de uso: <span className="font-medium text-gray-900">{data.processingStats.peakHour}</span>
            </p>
          </div>
        </div>
      </div>

      {/* Processing Stats & Top Users */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Processing Stats */}
        <div className="bg-white rounded-lg shadow p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Estatísticas de Processamento</h2>
          <div className="space-y-4">
            <div className="flex items-center justify-between">
              <span className="text-sm text-gray-500">Taxa de Sucesso</span>
              <span className="text-lg font-medium text-green-600">{data.processingStats.success}%</span>
            </div>
            <div className="w-full bg-gray-200 rounded-full h-2">
              <div
                className="bg-green-500 h-2 rounded-full"
                style={{ width: `${data.processingStats.success}%` }}
              />
            </div>

            <div className="flex items-center justify-between pt-4">
              <span className="text-sm text-gray-500">Taxa de Falha</span>
              <span className="text-lg font-medium text-red-600">{data.processingStats.failed}%</span>
            </div>
            <div className="w-full bg-gray-200 rounded-full h-2">
              <div
                className="bg-red-500 h-2 rounded-full"
                style={{ width: `${data.processingStats.failed * 10}%` }}
              />
            </div>

            <div className="pt-4 border-t mt-4">
              <div className="flex items-center justify-between">
                <span className="text-sm text-gray-500">Tempo Médio</span>
                <span className="text-lg font-medium text-gray-900">{data.processingStats.avgTime}s</span>
              </div>
            </div>

            <div className="pt-2">
              <div className="flex items-center justify-between">
                <span className="text-sm text-gray-500">Horário de Pico</span>
                <span className="text-lg font-medium text-gray-900">{data.processingStats.peakHour}</span>
              </div>
            </div>
          </div>
        </div>

        {/* Top Users */}
        <div className="lg:col-span-2 bg-white rounded-lg shadow">
          <div className="px-6 py-4 border-b border-gray-200">
            <h2 className="text-lg font-semibold text-gray-900">Top Usuários</h2>
            <p className="text-sm text-gray-500">Usuários com mais operações no período</p>
          </div>
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-gray-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    #
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Usuário
                  </th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Plano
                  </th>
                  <th className="px-6 py-3 text-right text-xs font-medium text-gray-500 uppercase tracking-wider">
                    Operações
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-200">
                {data.topUsers.map((user, index) => (
                  <tr key={user.email} className="hover:bg-gray-50">
                    <td className="px-6 py-4 whitespace-nowrap">
                      <span
                        className={`inline-flex items-center justify-center w-6 h-6 rounded-full text-xs font-medium ${
                          index === 0
                            ? 'bg-yellow-100 text-yellow-800'
                            : index === 1
                            ? 'bg-gray-100 text-gray-800'
                            : index === 2
                            ? 'bg-amber-100 text-amber-800'
                            : 'bg-gray-50 text-gray-600'
                        }`}
                      >
                        {index + 1}
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      <div>
                        <p className="text-sm font-medium text-gray-900">{user.name}</p>
                        <p className="text-sm text-gray-500">{user.email}</p>
                      </div>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap">
                      <span
                        className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${
                          user.plan === 'premium'
                            ? 'bg-amber-100 text-amber-800'
                            : 'bg-gray-100 text-gray-800'
                        }`}
                      >
                        {user.plan === 'premium' ? 'Premium' : 'Gratuito'}
                      </span>
                    </td>
                    <td className="px-6 py-4 whitespace-nowrap text-right">
                      <p className="text-sm font-medium text-gray-900">{formatNumber(user.operations)}</p>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>

      {/* System Health */}
      <div className="bg-gradient-to-r from-green-600 to-green-700 rounded-lg shadow p-6 text-white">
        <div className="flex items-center gap-4">
          <div className="p-3 bg-white/20 rounded-full">
            <Server className="w-8 h-8" />
          </div>
          <div>
            <h3 className="text-lg font-semibold">Sistema Operacional</h3>
            <p className="text-green-100">
              Todos os serviços funcionando normalmente. Taxa de sucesso: {data.processingStats.success}%
            </p>
          </div>
        </div>
      </div>
    </div>
  );
}

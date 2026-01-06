'use client';

import { ReactNode } from 'react';
import Link from 'next/link';
import { ChevronRight, Home } from 'lucide-react';

interface ToolPageLayoutProps {
  title: string;
  description: string;
  icon?: ReactNode;
  children: ReactNode;
}

export function ToolPageLayout({
  title,
  description,
  icon,
  children,
}: ToolPageLayoutProps) {
  return (
    <div className="min-h-screen bg-gray-50">
      {/* Breadcrumb */}
      <div className="bg-white border-b">
        <div className="max-w-4xl mx-auto px-4 py-3">
          <nav className="flex items-center gap-2 text-sm text-gray-600">
            <Link href="/" className="hover:text-blue-600 flex items-center gap-1">
              <Home className="w-4 h-4" />
              <span>Início</span>
            </Link>
            <ChevronRight className="w-4 h-4" />
            <span className="text-gray-900 font-medium">{title}</span>
          </nav>
        </div>
      </div>

      {/* Header */}
      <div className="bg-white border-b">
        <div className="max-w-4xl mx-auto px-4 py-8">
          <div className="flex items-center gap-4">
            {icon && (
              <div className="w-16 h-16 bg-blue-100 rounded-xl flex items-center justify-center text-blue-600">
                {icon}
              </div>
            )}
            <div>
              <h1 className="text-3xl font-bold text-gray-900">{title}</h1>
              <p className="text-gray-600 mt-1">{description}</p>
            </div>
          </div>
        </div>
      </div>

      {/* Content */}
      <div className="max-w-4xl mx-auto px-4 py-8">
        <div className="bg-white rounded-xl shadow-sm border p-6">
          {children}
        </div>
      </div>

      {/* Footer hint */}
      <div className="max-w-4xl mx-auto px-4 pb-8">
        <p className="text-center text-sm text-gray-500">
          Arquivos são automaticamente excluídos após 1 hora.
          <Link href="/precos" className="text-blue-600 hover:underline ml-1">
            Assine Premium
          </Link>
          {' '}para 24 horas de retenção.
        </p>
      </div>
    </div>
  );
}

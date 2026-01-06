import Link from 'next/link';

export default function LegalLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="min-h-screen bg-slate-50">
      {/* Header */}
      <header className="bg-white border-b">
        <div className="max-w-4xl mx-auto px-4 py-4">
          <Link href="/" className="text-xl font-bold text-blue-600">
            PDF Brasil
          </Link>
        </div>
      </header>

      {/* Content */}
      <main className="max-w-4xl mx-auto px-4 py-8">
        <div className="bg-white rounded-lg shadow-sm p-8">
          {children}
        </div>
      </main>

      {/* Footer */}
      <footer className="bg-white border-t mt-8">
        <div className="max-w-4xl mx-auto px-4 py-6">
          <nav className="flex flex-wrap gap-4 text-sm text-slate-600">
            <Link href="/termos" className="hover:text-blue-600">
              Termos de Uso
            </Link>
            <Link href="/privacidade" className="hover:text-blue-600">
              Privacidade
            </Link>
            <Link href="/cookies" className="hover:text-blue-600">
              Cookies
            </Link>
            <Link href="/" className="hover:text-blue-600">
              Voltar ao Início
            </Link>
          </nav>
          <p className="mt-4 text-xs text-slate-500">
            © {new Date().getFullYear()} PDF Brasil. Todos os direitos reservados.
          </p>
        </div>
      </footer>
    </div>
  );
}

'use client';

import { ChevronDown } from 'lucide-react';
import { useState } from 'react';

interface FaqItemProps {
  question: string;
  answer: string;
}

function FaqItem({ question, answer }: FaqItemProps) {
  const [isOpen, setIsOpen] = useState(false);

  return (
    <div className="border-b border-gray-200 last:border-0">
      <button
        onClick={() => setIsOpen(!isOpen)}
        className="w-full py-4 flex items-center justify-between text-left hover:bg-gray-50 transition-colors"
      >
        <h3 className="font-medium text-gray-900">{question}</h3>
        <ChevronDown
          className={`w-5 h-5 text-gray-500 transition-transform ${
            isOpen ? 'rotate-180' : ''
          }`}
        />
      </button>
      {isOpen && (
        <div className="pb-4 text-gray-600">
          <p>{answer}</p>
        </div>
      )}
    </div>
  );
}

export function MergeSeoContent() {
  return (
    <div className="mt-16 max-w-4xl mx-auto">
      {/* How it works */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold text-gray-900 mb-6">Como Funciona</h2>
        <div className="grid md:grid-cols-4 gap-6">
          <div className="text-center">
            <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-3">
              <span className="text-xl font-bold text-blue-600">1</span>
            </div>
            <h3 className="font-medium mb-2">Selecione</h3>
            <p className="text-sm text-gray-600">
              Arraste seus PDFs ou clique para selecionar
            </p>
          </div>
          <div className="text-center">
            <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-3">
              <span className="text-xl font-bold text-blue-600">2</span>
            </div>
            <h3 className="font-medium mb-2">Organize</h3>
            <p className="text-sm text-gray-600">
              Arraste para reordenar os arquivos
            </p>
          </div>
          <div className="text-center">
            <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-3">
              <span className="text-xl font-bold text-blue-600">3</span>
            </div>
            <h3 className="font-medium mb-2">Una</h3>
            <p className="text-sm text-gray-600">
              Clique em &quot;Unir PDFs&quot; e aguarde
            </p>
          </div>
          <div className="text-center">
            <div className="w-12 h-12 bg-blue-100 rounded-full flex items-center justify-center mx-auto mb-3">
              <span className="text-xl font-bold text-blue-600">4</span>
            </div>
            <h3 className="font-medium mb-2">Baixe</h3>
            <p className="text-sm text-gray-600">
              Faça download do PDF combinado
            </p>
          </div>
        </div>
      </section>

      {/* Why choose us */}
      <section className="mb-12 bg-gray-50 rounded-xl p-6">
        <h2 className="text-2xl font-bold text-gray-900 mb-6">
          Por Que Escolher o PDF Brasil?
        </h2>
        <div className="grid md:grid-cols-2 gap-4">
          <div className="flex items-start gap-3">
            <span className="text-green-500 text-xl">✓</span>
            <div>
              <h3 className="font-medium">Grátis</h3>
              <p className="text-sm text-gray-600">
                Una até 3 arquivos sem custo algum
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <span className="text-green-500 text-xl">✓</span>
            <div>
              <h3 className="font-medium">Rápido</h3>
              <p className="text-sm text-gray-600">
                Processamento em segundos
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <span className="text-green-500 text-xl">✓</span>
            <div>
              <h3 className="font-medium">Seguro</h3>
              <p className="text-sm text-gray-600">
                Arquivos deletados após 1 hora
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <span className="text-green-500 text-xl">✓</span>
            <div>
              <h3 className="font-medium">Brasileiro</h3>
              <p className="text-sm text-gray-600">
                Servidores no Brasil, suporte em PT-BR
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <span className="text-green-500 text-xl">✓</span>
            <div>
              <h3 className="font-medium">Sem Cadastro</h3>
              <p className="text-sm text-gray-600">
                Use imediatamente, sem login
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <span className="text-green-500 text-xl">✓</span>
            <div>
              <h3 className="font-medium">Qualidade</h3>
              <p className="text-sm text-gray-600">
                Mantém a qualidade original dos PDFs
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* FAQ */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold text-gray-900 mb-6">
          Perguntas Frequentes
        </h2>
        <div className="bg-white rounded-xl border">
          <FaqItem
            question="Posso unir PDFs protegidos por senha?"
            answer="No momento, não suportamos PDFs com senha. Remova a proteção antes de fazer o upload usando nossa ferramenta de desbloqueio."
          />
          <FaqItem
            question="Qual o limite de arquivos?"
            answer="No plano gratuito você pode unir até 3 arquivos de 15 MB no total. Com o plano Premium, são 50 arquivos e 100 MB."
          />
          <FaqItem
            question="Meus arquivos ficam salvos no servidor?"
            answer="Não. Todos os arquivos são automaticamente deletados após 1 hora. Priorizamos sua privacidade e segurança."
          />
          <FaqItem
            question="Funciona em celular?"
            answer="Sim! Nossa ferramenta é totalmente responsiva e funciona perfeitamente em smartphones e tablets."
          />
          <FaqItem
            question="A ordem dos PDFs é preservada?"
            answer="Sim! O PDF final segue exatamente a ordem que você definir. Use o drag & drop para reorganizar antes de unir."
          />
        </div>
      </section>

      {/* Use cases */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold text-gray-900 mb-6">
          Quando Usar a União de PDFs?
        </h2>
        <p className="text-gray-600 mb-4">
          Unir PDFs é útil em diversas situações do dia a dia:
        </p>
        <ul className="space-y-2 text-gray-600">
          <li className="flex items-start gap-2">
            <span className="text-blue-500">•</span>
            <span>Compilar documentos para processos jurídicos</span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-blue-500">•</span>
            <span>Unir capítulos de um e-book ou apostila</span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-blue-500">•</span>
            <span>Consolidar relatórios mensais em um único arquivo</span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-blue-500">•</span>
            <span>Combinar contratos e anexos para assinatura</span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-blue-500">•</span>
            <span>Preparar apresentações completas para reuniões</span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-blue-500">•</span>
            <span>Organizar documentos pessoais (RG, CPF, comprovantes)</span>
          </li>
        </ul>
      </section>

      {/* About the tool */}
      <section className="text-gray-600 text-sm">
        <h2 className="text-xl font-bold text-gray-900 mb-4">
          O que é Unir PDF?
        </h2>
        <p className="mb-3">
          Unir PDF (também conhecido como merge PDF ou combinar PDF) é o
          processo de juntar múltiplos documentos PDF em um único arquivo. Essa
          ferramenta é essencial para quem trabalha com documentos digitais e
          precisa organizar informações de forma eficiente.
        </p>
        <p className="mb-3">
          O PDF Brasil oferece uma solução gratuita, rápida e segura para unir
          seus PDFs online. Não é necessário instalar nenhum software - basta
          fazer o upload dos arquivos, organizar na ordem desejada e baixar o
          resultado.
        </p>
        <p>
          Nossa ferramenta processa os arquivos em servidores seguros no Brasil
          e garante que seus documentos sejam automaticamente excluídos após o
          processamento, protegendo sua privacidade.
        </p>
      </section>
    </div>
  );
}

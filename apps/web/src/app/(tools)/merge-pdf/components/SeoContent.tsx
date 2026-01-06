// app/merge-pdf/components/SeoContent.tsx

export function SeoContent() {
  return (
    <div className="mt-16 max-w-4xl mx-auto space-y-12">
      {/* Como Funciona */}
      <section>
        <h2 className="text-2xl font-bold mb-4">Como Funciona</h2>
        <ol className="space-y-3 list-decimal list-inside text-muted-foreground">
          <li>
            Selecione os arquivos PDF que deseja unir clicando na área de upload
            ou arrastando-os
          </li>
          <li>
            Arraste os arquivos para reordenar conforme necessário (opcional)
          </li>
          <li>Clique no botão &quot;Unir PDFs&quot; para processar</li>
          <li>Aguarde alguns segundos enquanto processamos seus arquivos</li>
          <li>Baixe o arquivo PDF unido automaticamente</li>
        </ol>
      </section>

      {/* Por Que Escolher */}
      <section>
        <h2 className="text-2xl font-bold mb-4">
          Por Que Escolher o PDF Brasil?
        </h2>
        <div className="grid md:grid-cols-2 gap-4">
          <div className="p-4 bg-card rounded-lg border">
            <h3 className="font-semibold mb-2">Grátis e Sem Cadastro</h3>
            <p className="text-sm text-muted-foreground">
              Una até 3 arquivos PDF gratuitamente, sem necessidade de criar
              conta ou fazer login.
            </p>
          </div>

          <div className="p-4 bg-card rounded-lg border">
            <h3 className="font-semibold mb-2">Rápido e Eficiente</h3>
            <p className="text-sm text-muted-foreground">
              Processamento em servidores brasileiros garante velocidade e baixa
              latência.
            </p>
          </div>

          <div className="p-4 bg-card rounded-lg border">
            <h3 className="font-semibold mb-2">100% Seguro</h3>
            <p className="text-sm text-muted-foreground">
              Seus arquivos são automaticamente deletados após 1 hora.
              Priorizamos sua privacidade.
            </p>
          </div>

          <div className="p-4 bg-card rounded-lg border">
            <h3 className="font-semibold mb-2">Feito para Brasileiros</h3>
            <p className="text-sm text-muted-foreground">
              Interface em português, suporte local e servidores no Brasil.
            </p>
          </div>
        </div>
      </section>

      {/* Quando Usar */}
      <section>
        <h2 className="text-2xl font-bold mb-4">Quando Usar a União de PDFs?</h2>
        <p className="text-muted-foreground mb-4">
          Unir PDFs é útil em diversas situações do dia a dia, seja para uso
          pessoal ou profissional:
        </p>
        <ul className="space-y-2 text-muted-foreground">
          <li className="flex items-start gap-2">
            <span className="text-primary mt-1">•</span>
            <span>
              <strong>Documentos jurídicos:</strong> Compile petições, contratos
              e anexos em um único arquivo
            </span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-primary mt-1">•</span>
            <span>
              <strong>Materiais educacionais:</strong> Una capítulos de
              apostilas, e-books ou trabalhos acadêmicos
            </span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-primary mt-1">•</span>
            <span>
              <strong>Relatórios empresariais:</strong> Consolide relatórios
              mensais, apresentações e análises
            </span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-primary mt-1">•</span>
            <span>
              <strong>Contratos e propostas:</strong> Combine documentos
              contratuais com termos e condições
            </span>
          </li>
          <li className="flex items-start gap-2">
            <span className="text-primary mt-1">•</span>
            <span>
              <strong>Processos seletivos:</strong> Una currículo, portfólio e
              certificados em uma única candidatura
            </span>
          </li>
        </ul>
      </section>

      {/* FAQ */}
      <section>
        <h2 className="text-2xl font-bold mb-6">Perguntas Frequentes</h2>

        <div className="space-y-6">
          <div>
            <h3 className="font-semibold mb-2">
              Posso unir PDFs protegidos por senha?
            </h3>
            <p className="text-sm text-muted-foreground">
              No momento, não suportamos PDFs com proteção por senha. Você
              precisará remover a senha do documento antes de fazer o upload
              para unir com outros arquivos.
            </p>
          </div>

          <div>
            <h3 className="font-semibold mb-2">
              Qual o limite de arquivos e tamanho?
            </h3>
            <p className="text-sm text-muted-foreground">
              No plano gratuito você pode unir até 3 arquivos PDF com tamanho
              total de até 15 MB. Com o plano Premium, são 50 arquivos e 100 MB
              de tamanho total, além de operações ilimitadas por dia.
            </p>
          </div>

          <div>
            <h3 className="font-semibold mb-2">
              Meus arquivos ficam salvos no servidor?
            </h3>
            <p className="text-sm text-muted-foreground">
              Não. Todos os arquivos enviados e gerados são automaticamente
              deletados após 1 hora. Levamos sua privacidade a sério e não
              armazenamos seus documentos.
            </p>
          </div>

          <div>
            <h3 className="font-semibold mb-2">Funciona em celular e tablet?</h3>
            <p className="text-sm text-muted-foreground">
              Sim! Nossa ferramenta é totalmente responsiva e funciona
              perfeitamente em smartphones e tablets através do navegador, sem
              necessidade de instalar aplicativos.
            </p>
          </div>

          <div>
            <h3 className="font-semibold mb-2">A ordem dos arquivos importa?</h3>
            <p className="text-sm text-muted-foreground">
              Sim. Os PDFs são unidos na ordem que você definir. Você pode
              arrastar e reordenar os arquivos antes de clicar em &quot;Unir
              PDFs&quot; para obter o resultado desejado.
            </p>
          </div>

          <div>
            <h3 className="font-semibold mb-2">Preciso criar uma conta?</h3>
            <p className="text-sm text-muted-foreground">
              Não é necessário criar conta para usar a ferramenta gratuitamente.
              Apenas usuários Premium precisam fazer cadastro para acessar
              recursos avançados e operações ilimitadas.
            </p>
          </div>
        </div>
      </section>

      {/* SEO Text */}
      <section className="text-sm text-muted-foreground leading-relaxed">
        <p className="mb-4">
          O PDF Brasil é a solução ideal para quem precisa unir, combinar ou
          mesclar múltiplos arquivos PDF em um único documento de forma rápida e
          segura. Nossa ferramenta online permite que você junte PDFs sem
          complicação, mantendo a qualidade original dos documentos.
        </p>
        <p>
          Diferente de outras ferramentas de merge PDF disponíveis no mercado, o
          PDF Brasil foi desenvolvido especificamente para o público brasileiro,
          com servidores localizados no Brasil para garantir velocidade e
          conformidade com a LGPD. Seja você um advogado que precisa compilar
          documentos, um estudante unindo capítulos de apostila, ou um
          profissional consolidando relatórios, nossa plataforma oferece a
          solução perfeita para suas necessidades.
        </p>
      </section>
    </div>
  );
}

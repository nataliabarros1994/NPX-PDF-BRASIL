import { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Política de Cookies | PDF Brasil',
  description: 'Política de cookies do PDF Brasil - como usamos cookies e tecnologias similares.',
};

export default function CookiesPage() {
  return (
    <article className="prose prose-slate max-w-none">
      <h1>Política de Cookies</h1>
      <p className="text-slate-500">Última atualização: {new Date().toLocaleDateString('pt-BR')}</p>

      <p>
        Esta Política de Cookies explica como o PDF Brasil utiliza cookies e tecnologias
        similares para reconhecer você quando visita nosso site. Ela explica o que são
        essas tecnologias, por que as usamos e seus direitos de controlá-las.
      </p>

      <h2>1. O que são Cookies?</h2>
      <p>
        Cookies são pequenos arquivos de texto armazenados em seu dispositivo (computador,
        tablet ou celular) quando você visita um site. Eles são amplamente utilizados para
        fazer sites funcionarem de forma mais eficiente e fornecer informações aos
        proprietários do site.
      </p>

      <h2>2. Tipos de Cookies que Utilizamos</h2>

      <h3>2.1 Cookies Estritamente Necessários</h3>
      <p>
        Estes cookies são essenciais para o funcionamento do site. Sem eles, o site
        não funciona corretamente.
      </p>
      <table className="w-full">
        <thead>
          <tr>
            <th className="text-left">Cookie</th>
            <th className="text-left">Finalidade</th>
            <th className="text-left">Duração</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td>session_token</td>
            <td>Manter sua sessão de login</td>
            <td>7 dias</td>
          </tr>
          <tr>
            <td>refresh_token</td>
            <td>Renovar sua autenticação</td>
            <td>30 dias</td>
          </tr>
          <tr>
            <td>csrf_token</td>
            <td>Proteção contra ataques CSRF</td>
            <td>Sessão</td>
          </tr>
        </tbody>
      </table>

      <h3>2.2 Cookies de Desempenho</h3>
      <p>
        Estes cookies nos ajudam a entender como os visitantes interagem com nosso site,
        coletando informações de forma anônima.
      </p>
      <table className="w-full">
        <thead>
          <tr>
            <th className="text-left">Cookie</th>
            <th className="text-left">Finalidade</th>
            <th className="text-left">Duração</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td>_ga</td>
            <td>Google Analytics - identificador único</td>
            <td>2 anos</td>
          </tr>
          <tr>
            <td>_gid</td>
            <td>Google Analytics - identificador de sessão</td>
            <td>24 horas</td>
          </tr>
        </tbody>
      </table>

      <h3>2.3 Cookies Funcionais</h3>
      <p>
        Estes cookies permitem funcionalidades aprimoradas e personalização.
      </p>
      <table className="w-full">
        <thead>
          <tr>
            <th className="text-left">Cookie</th>
            <th className="text-left">Finalidade</th>
            <th className="text-left">Duração</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td>theme</td>
            <td>Preferência de tema (claro/escuro)</td>
            <td>1 ano</td>
          </tr>
          <tr>
            <td>language</td>
            <td>Preferência de idioma</td>
            <td>1 ano</td>
          </tr>
          <tr>
            <td>cookie_consent</td>
            <td>Registro do seu consentimento de cookies</td>
            <td>1 ano</td>
          </tr>
        </tbody>
      </table>

      <h2>3. Cookies de Terceiros</h2>
      <p>
        Podemos utilizar serviços de terceiros que também definem cookies:
      </p>
      <ul>
        <li>
          <strong>Google Analytics:</strong> para análise de tráfego e comportamento
          de uso. <a href="https://policies.google.com/privacy" className="text-blue-600" target="_blank" rel="noopener noreferrer">
            Política de Privacidade do Google
          </a>
        </li>
        <li>
          <strong>ASAAS (Pagamentos):</strong> para processamento seguro de pagamentos.
          Os cookies são definidos apenas na página de checkout.
        </li>
      </ul>

      <h2>4. Como Gerenciar Cookies</h2>

      <h3>4.1 Configurações do Navegador</h3>
      <p>
        A maioria dos navegadores permite controlar cookies através das configurações.
        Veja como fazer em cada navegador:
      </p>
      <ul>
        <li>
          <a href="https://support.google.com/chrome/answer/95647" className="text-blue-600" target="_blank" rel="noopener noreferrer">
            Google Chrome
          </a>
        </li>
        <li>
          <a href="https://support.mozilla.org/pt-BR/kb/protecao-aprimorada-contra-rastreamento-firefox-desktop" className="text-blue-600" target="_blank" rel="noopener noreferrer">
            Mozilla Firefox
          </a>
        </li>
        <li>
          <a href="https://support.apple.com/pt-br/guide/safari/sfri11471/mac" className="text-blue-600" target="_blank" rel="noopener noreferrer">
            Safari
          </a>
        </li>
        <li>
          <a href="https://support.microsoft.com/pt-br/microsoft-edge/excluir-cookies-no-microsoft-edge-63947406-40ac-c3b8-57b9-2a946a29ae09" className="text-blue-600" target="_blank" rel="noopener noreferrer">
            Microsoft Edge
          </a>
        </li>
      </ul>

      <h3>4.2 Opt-out de Analytics</h3>
      <p>
        Para desativar o Google Analytics especificamente, você pode instalar o
        <a href="https://tools.google.com/dlpage/gaoptout" className="text-blue-600" target="_blank" rel="noopener noreferrer">
          {' '}complemento de desativação do Google Analytics
        </a>.
      </p>

      <h2>5. Consequências de Desativar Cookies</h2>
      <p>
        Se você optar por bloquear cookies, algumas funcionalidades do site podem
        não funcionar corretamente:
      </p>
      <ul>
        <li>Você precisará fazer login novamente a cada visita</li>
        <li>Suas preferências não serão salvas</li>
        <li>Algumas ferramentas podem não funcionar adequadamente</li>
      </ul>

      <h2>6. Armazenamento Local (Local Storage)</h2>
      <p>
        Além de cookies, também utilizamos o armazenamento local do navegador para:
      </p>
      <ul>
        <li>Salvar o estado do seu trabalho em andamento</li>
        <li>Armazenar preferências de interface</li>
        <li>Cache de dados para melhor desempenho</li>
      </ul>
      <p>
        O armazenamento local pode ser limpo através das configurações do seu navegador.
      </p>

      <h2>7. Atualizações desta Política</h2>
      <p>
        Podemos atualizar esta Política de Cookies periodicamente para refletir
        mudanças nas tecnologias que utilizamos. Recomendamos revisar esta página
        regularmente. A data da última atualização está indicada no topo.
      </p>

      <h2>8. Contato</h2>
      <p>
        Se você tiver dúvidas sobre o uso de cookies no PDF Brasil:
      </p>
      <ul>
        <li>E-mail: privacidade@pdfbrasil.com.br</li>
        <li>Website: www.pdfbrasil.com.br</li>
      </ul>

      <div className="mt-8 p-4 bg-amber-50 rounded-lg">
        <p className="text-sm text-amber-800">
          <strong>Nota:</strong> Ao continuar navegando em nosso site, você concorda
          com o uso de cookies conforme descrito nesta política. Você pode alterar
          suas preferências a qualquer momento através das configurações do seu navegador.
        </p>
      </div>
    </article>
  );
}

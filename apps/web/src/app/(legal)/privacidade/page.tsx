import { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Política de Privacidade | PDF Brasil',
  description: 'Política de privacidade e proteção de dados do PDF Brasil conforme LGPD.',
};

export default function PrivacidadePage() {
  return (
    <article className="prose prose-slate max-w-none">
      <h1>Política de Privacidade</h1>
      <p className="text-slate-500">Última atualização: {new Date().toLocaleDateString('pt-BR')}</p>

      <p>
        O PDF Brasil está comprometido com a proteção de seus dados pessoais e com o
        cumprimento da Lei Geral de Proteção de Dados (LGPD - Lei nº 13.709/2018).
        Esta Política de Privacidade explica como coletamos, usamos, armazenamos e
        protegemos suas informações.
      </p>

      <h2>1. Dados que Coletamos</h2>

      <h3>1.1 Dados Fornecidos por Você</h3>
      <ul>
        <li><strong>Dados de Cadastro:</strong> nome, e-mail, senha (criptografada)</li>
        <li><strong>Dados de Pagamento:</strong> processados diretamente por nossa parceira de pagamentos (ASAAS), não armazenamos dados de cartão</li>
        <li><strong>Arquivos Enviados:</strong> PDFs e outros documentos enviados para processamento</li>
      </ul>

      <h3>1.2 Dados Coletados Automaticamente</h3>
      <ul>
        <li><strong>Dados de Uso:</strong> ferramentas utilizadas, frequência de uso, horários de acesso</li>
        <li><strong>Dados Técnicos:</strong> endereço IP, tipo de navegador, sistema operacional, dispositivo</li>
        <li><strong>Cookies:</strong> conforme descrito em nossa <a href="/cookies" className="text-blue-600">Política de Cookies</a></li>
      </ul>

      <h2>2. Como Usamos seus Dados</h2>
      <p>Utilizamos seus dados para:</p>
      <ul>
        <li><strong>Fornecer o Serviço:</strong> processar seus arquivos PDF conforme solicitado</li>
        <li><strong>Gerenciar sua Conta:</strong> autenticação, preferências, histórico</li>
        <li><strong>Processar Pagamentos:</strong> cobranças, faturas, reembolsos</li>
        <li><strong>Comunicação:</strong> notificações importantes sobre o Serviço, atualizações</li>
        <li><strong>Melhorias:</strong> analisar uso para aprimorar nosso Serviço</li>
        <li><strong>Segurança:</strong> detectar e prevenir fraudes ou abusos</li>
        <li><strong>Obrigações Legais:</strong> cumprir exigências legais quando aplicável</li>
      </ul>

      <h2>3. Base Legal para o Tratamento (LGPD)</h2>
      <p>Tratamos seus dados com base nas seguintes hipóteses legais:</p>
      <ul>
        <li><strong>Execução de Contrato:</strong> para fornecer o Serviço contratado (Art. 7º, V)</li>
        <li><strong>Consentimento:</strong> quando você aceita esta política (Art. 7º, I)</li>
        <li><strong>Legítimo Interesse:</strong> para melhorias e segurança do Serviço (Art. 7º, IX)</li>
        <li><strong>Cumprimento de Obrigação Legal:</strong> quando exigido por lei (Art. 7º, II)</li>
      </ul>

      <h2>4. Compartilhamento de Dados</h2>
      <p>Seus dados podem ser compartilhados com:</p>
      <ul>
        <li><strong>ASAAS:</strong> processamento de pagamentos</li>
        <li><strong>Provedores de Infraestrutura:</strong> servidores e armazenamento</li>
        <li><strong>Autoridades:</strong> quando exigido por ordem judicial ou lei</li>
      </ul>
      <p>
        <strong>Não vendemos, alugamos ou comercializamos seus dados pessoais.</strong>
      </p>

      <h2>5. Segurança dos Arquivos</h2>
      <p>
        A segurança dos seus arquivos é nossa prioridade:
      </p>
      <ul>
        <li>Todos os arquivos são transmitidos via conexão criptografada (HTTPS/TLS)</li>
        <li>Arquivos são processados em servidores seguros</li>
        <li>Arquivos de usuários gratuitos são excluídos automaticamente após <strong>1 hora</strong></li>
        <li>Arquivos de usuários Premium são excluídos automaticamente após <strong>24 horas</strong></li>
        <li>Não acessamos o conteúdo dos seus arquivos, exceto para processamento técnico</li>
        <li>Funcionários não têm acesso aos seus arquivos</li>
      </ul>

      <h2>6. Retenção de Dados</h2>
      <table className="w-full">
        <thead>
          <tr>
            <th className="text-left">Tipo de Dado</th>
            <th className="text-left">Período de Retenção</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td>Arquivos Processados (Gratuito)</td>
            <td>1 hora</td>
          </tr>
          <tr>
            <td>Arquivos Processados (Premium)</td>
            <td>24 horas</td>
          </tr>
          <tr>
            <td>Dados de Conta</td>
            <td>Enquanto a conta estiver ativa</td>
          </tr>
          <tr>
            <td>Dados de Pagamento</td>
            <td>5 anos (exigência fiscal)</td>
          </tr>
          <tr>
            <td>Logs de Acesso</td>
            <td>6 meses</td>
          </tr>
        </tbody>
      </table>

      <h2>7. Seus Direitos (LGPD)</h2>
      <p>
        Conforme a LGPD, você tem os seguintes direitos sobre seus dados pessoais:
      </p>
      <ul>
        <li><strong>Confirmação e Acesso:</strong> saber se tratamos seus dados e acessá-los</li>
        <li><strong>Correção:</strong> corrigir dados incompletos, inexatos ou desatualizados</li>
        <li><strong>Anonimização ou Bloqueio:</strong> de dados desnecessários ou excessivos</li>
        <li><strong>Portabilidade:</strong> transferir seus dados para outro serviço</li>
        <li><strong>Eliminação:</strong> excluir dados tratados com base no consentimento</li>
        <li><strong>Informação:</strong> saber com quem compartilhamos seus dados</li>
        <li><strong>Revogação:</strong> revogar o consentimento a qualquer momento</li>
        <li><strong>Oposição:</strong> opor-se ao tratamento em certas situações</li>
      </ul>
      <p>
        Para exercer seus direitos, entre em contato através do e-mail:
        <strong> privacidade@pdfbrasil.com.br</strong>
      </p>

      <h2>8. Cookies e Tecnologias Similares</h2>
      <p>
        Utilizamos cookies para melhorar sua experiência. Para informações detalhadas,
        consulte nossa <a href="/cookies" className="text-blue-600">Política de Cookies</a>.
      </p>

      <h2>9. Transferência Internacional</h2>
      <p>
        Nossos servidores podem estar localizados fora do Brasil. Quando isso ocorre,
        garantimos que a transferência é feita de acordo com a LGPD, com medidas
        adequadas de proteção.
      </p>

      <h2>10. Menores de Idade</h2>
      <p>
        O PDF Brasil não é destinado a menores de 18 anos. Não coletamos intencionalmente
        dados de menores. Se tomarmos conhecimento de que coletamos dados de um menor,
        os excluiremos imediatamente.
      </p>

      <h2>11. Alterações nesta Política</h2>
      <p>
        Podemos atualizar esta Política periodicamente. Notificaremos sobre mudanças
        significativas através do e-mail cadastrado ou por aviso no Serviço. A data
        da última atualização está indicada no topo desta página.
      </p>

      <h2>12. Encarregado de Dados (DPO)</h2>
      <p>
        Para questões relacionadas à proteção de dados pessoais, entre em contato com
        nosso Encarregado de Proteção de Dados:
      </p>
      <ul>
        <li><strong>E-mail:</strong> privacidade@pdfbrasil.com.br</li>
        <li><strong>Assunto:</strong> &quot;LGPD - [sua solicitação]&quot;</li>
      </ul>

      <h2>13. Contato</h2>
      <p>
        Para dúvidas gerais sobre esta Política de Privacidade:
      </p>
      <ul>
        <li>E-mail: contato@pdfbrasil.com.br</li>
        <li>Website: www.pdfbrasil.com.br</li>
      </ul>

      <div className="mt-8 p-4 bg-blue-50 rounded-lg">
        <p className="text-sm text-blue-800">
          <strong>Compromisso com sua Privacidade:</strong> O PDF Brasil foi desenvolvido
          com privacidade em mente. Seus arquivos são processados e excluídos
          automaticamente. Não vendemos seus dados. Sua confiança é essencial para nós.
        </p>
      </div>
    </article>
  );
}

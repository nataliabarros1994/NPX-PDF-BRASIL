import { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Termos de Uso | PDF Brasil',
  description: 'Termos de uso e condições do serviço PDF Brasil.',
};

export default function TermosPage() {
  return (
    <article className="prose prose-slate max-w-none">
      <h1>Termos de Uso</h1>
      <p className="text-slate-500">Última atualização: {new Date().toLocaleDateString('pt-BR')}</p>

      <h2>1. Aceitação dos Termos</h2>
      <p>
        Ao acessar e utilizar o PDF Brasil (&quot;Serviço&quot;), você concorda em cumprir e estar vinculado
        a estes Termos de Uso. Se você não concordar com qualquer parte destes termos, não
        poderá acessar ou utilizar nosso Serviço.
      </p>

      <h2>2. Descrição do Serviço</h2>
      <p>
        O PDF Brasil é uma plataforma online que oferece ferramentas para manipulação de
        arquivos PDF, incluindo, mas não se limitando a:
      </p>
      <ul>
        <li>Juntar e dividir PDFs</li>
        <li>Comprimir arquivos PDF</li>
        <li>Converter PDFs para outros formatos (imagem, Word, Excel, PowerPoint)</li>
        <li>Converter documentos para PDF</li>
        <li>Adicionar marcas d&apos;água e numeração de páginas</li>
        <li>Proteger e desbloquear PDFs</li>
        <li>Assinar documentos digitalmente</li>
        <li>Reconhecimento óptico de caracteres (OCR)</li>
      </ul>

      <h2>3. Contas de Usuário</h2>
      <h3>3.1 Registro</h3>
      <p>
        Algumas funcionalidades do Serviço podem exigir a criação de uma conta. Você é
        responsável por manter a confidencialidade de suas credenciais de acesso.
      </p>

      <h3>3.2 Precisão das Informações</h3>
      <p>
        Você concorda em fornecer informações verdadeiras, precisas e completas durante
        o registro e manter essas informações atualizadas.
      </p>

      <h2>4. Planos e Pagamentos</h2>
      <h3>4.1 Plano Gratuito</h3>
      <p>O Plano Gratuito oferece:</p>
      <ul>
        <li>Até 5 operações por dia</li>
        <li>Arquivos de até 15 MB</li>
        <li>Até 3 arquivos por operação</li>
        <li>Retenção de arquivos por 1 hora</li>
      </ul>

      <h3>4.2 Plano Premium</h3>
      <p>O Plano Premium (R$ 9,90/mês ou R$ 79,90/ano) oferece:</p>
      <ul>
        <li>Operações ilimitadas</li>
        <li>Arquivos de até 100 MB</li>
        <li>Até 50 arquivos por operação</li>
        <li>Retenção de arquivos por 24 horas</li>
        <li>Processamento prioritário</li>
        <li>Sem marcas d&apos;água</li>
        <li>Acesso a todas as ferramentas</li>
      </ul>

      <h3>4.3 Cobrança e Renovação</h3>
      <p>
        Assinaturas são cobradas automaticamente no início de cada período de faturamento.
        Você pode cancelar a qualquer momento, mas não haverá reembolso proporcional por
        períodos não utilizados.
      </p>

      <h3>4.4 Métodos de Pagamento</h3>
      <p>
        Aceitamos PIX, cartão de crédito e boleto bancário. Os pagamentos são processados
        de forma segura através de nossa parceira de pagamentos (ASAAS).
      </p>

      <h2>5. Uso Aceitável</h2>
      <h3>5.1 Você concorda em NÃO:</h3>
      <ul>
        <li>Utilizar o Serviço para fins ilegais ou não autorizados</li>
        <li>Fazer upload de conteúdo que viole direitos autorais ou propriedade intelectual</li>
        <li>Fazer upload de malware, vírus ou código malicioso</li>
        <li>Tentar burlar limitações técnicas ou de uso</li>
        <li>Usar automação para abusar do Serviço</li>
        <li>Revender ou redistribuir o Serviço sem autorização</li>
        <li>Fazer upload de conteúdo ilegal, difamatório ou ofensivo</li>
      </ul>

      <h3>5.2 Seus Arquivos</h3>
      <p>
        Você mantém todos os direitos sobre os arquivos que faz upload. O PDF Brasil não
        reivindica propriedade sobre seu conteúdo. Processamos seus arquivos apenas para
        fornecer o Serviço solicitado.
      </p>

      <h2>6. Privacidade e Segurança dos Arquivos</h2>
      <p>
        Seus arquivos são processados em servidores seguros e são automaticamente
        excluídos após o período de retenção (1 hora para usuários gratuitos, 24 horas
        para Premium). Consulte nossa <a href="/privacidade" className="text-blue-600">Política de Privacidade</a> para
        mais detalhes.
      </p>

      <h2>7. Limitação de Responsabilidade</h2>
      <p>
        O PDF Brasil é fornecido &quot;como está&quot;, sem garantias de qualquer tipo. Não nos
        responsabilizamos por:
      </p>
      <ul>
        <li>Perda de dados durante o processamento</li>
        <li>Interrupções ou indisponibilidade do Serviço</li>
        <li>Danos indiretos, incidentais ou consequentes</li>
        <li>Uso indevido do Serviço por terceiros</li>
      </ul>
      <p>
        Recomendamos sempre manter backups de seus arquivos originais antes de
        processá-los em nosso Serviço.
      </p>

      <h2>8. Propriedade Intelectual</h2>
      <p>
        O PDF Brasil, incluindo sua marca, logotipo, design e código, é propriedade de
        seus desenvolvedores e está protegido por leis de propriedade intelectual. Você
        não pode copiar, modificar ou distribuir qualquer parte do Serviço sem autorização.
      </p>

      <h2>9. Modificações dos Termos</h2>
      <p>
        Podemos modificar estes Termos a qualquer momento. Notificaremos sobre mudanças
        significativas através do e-mail cadastrado ou por aviso no Serviço. O uso
        continuado após as alterações constitui aceitação dos novos Termos.
      </p>

      <h2>10. Rescisão</h2>
      <p>
        Podemos suspender ou encerrar seu acesso ao Serviço a qualquer momento, sem aviso
        prévio, caso você viole estes Termos. Você também pode cancelar sua conta a
        qualquer momento através das configurações de conta.
      </p>

      <h2>11. Lei Aplicável</h2>
      <p>
        Estes Termos são regidos pelas leis da República Federativa do Brasil. Qualquer
        disputa será resolvida nos tribunais da comarca de São Paulo, SP.
      </p>

      <h2>12. Contato</h2>
      <p>
        Para dúvidas sobre estes Termos, entre em contato:
      </p>
      <ul>
        <li>E-mail: contato@pdfbrasil.com.br</li>
        <li>Website: www.pdfbrasil.com.br</li>
      </ul>
    </article>
  );
}

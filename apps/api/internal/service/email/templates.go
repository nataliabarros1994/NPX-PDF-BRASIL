package email

const baseTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; margin: 0; padding: 0; background-color: #f8fafc; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #2563eb; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .header h1 { color: white; margin: 0; font-size: 24px; }
        .content { background-color: white; padding: 30px; border-radius: 0 0 8px 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .button { display: inline-block; background-color: #2563eb; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; margin: 20px 0; }
        .button:hover { background-color: #1d4ed8; }
        .footer { text-align: center; padding: 20px; color: #64748b; font-size: 12px; }
        .highlight { background-color: #f0f9ff; padding: 15px; border-radius: 6px; margin: 15px 0; }
        ul { padding-left: 20px; }
        li { margin: 8px 0; }
    </style>
</head>
<body>
    <div class="container">
        %s
        <div class="footer">
            <p>PDF Brasil - Ferramentas PDF Online</p>
            <p><a href="https://pdfbrasil.com.br">www.pdfbrasil.com.br</a></p>
            <p>Este é um e-mail automático, por favor não responda.</p>
        </div>
    </div>
</body>
</html>
`

const welcomeTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; margin: 0; padding: 0; background-color: #f8fafc; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #2563eb; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .header h1 { color: white; margin: 0; font-size: 24px; }
        .content { background-color: white; padding: 30px; border-radius: 0 0 8px 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .button { display: inline-block; background-color: #2563eb; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; margin: 20px 0; }
        .footer { text-align: center; padding: 20px; color: #64748b; font-size: 12px; }
        .highlight { background-color: #f0f9ff; padding: 15px; border-radius: 6px; margin: 15px 0; }
        ul { padding-left: 20px; }
        li { margin: 8px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>PDF Brasil</h1>
        </div>
        <div class="content">
            <h2>Bem-vindo, {{.Name}}!</h2>
            <p>Sua conta foi criada com sucesso. Agora você tem acesso às nossas ferramentas de PDF.</p>

            <div class="highlight">
                <strong>Com sua conta gratuita, você pode:</strong>
                <ul>
                    <li>Juntar e dividir PDFs</li>
                    <li>Comprimir arquivos PDF</li>
                    <li>Converter PDFs para imagens</li>
                    <li>E muito mais!</li>
                </ul>
            </div>

            <p>Quer aproveitar ainda mais? Conheça nosso <strong>Plano Premium</strong> por apenas R$ 9,90/mês:</p>
            <ul>
                <li>Operações ilimitadas</li>
                <li>Arquivos de até 100 MB</li>
                <li>Processamento prioritário</li>
                <li>Sem marcas d'água</li>
            </ul>

            <center>
                <a href="{{.BaseURL}}" class="button">Começar a Usar</a>
            </center>
        </div>
        <div class="footer">
            <p>PDF Brasil - Ferramentas PDF Online</p>
            <p><a href="https://pdfbrasil.com.br">www.pdfbrasil.com.br</a></p>
            <p>Este é um e-mail automático, por favor não responda.</p>
        </div>
    </div>
</body>
</html>
`

const passwordResetTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; margin: 0; padding: 0; background-color: #f8fafc; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #2563eb; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .header h1 { color: white; margin: 0; font-size: 24px; }
        .content { background-color: white; padding: 30px; border-radius: 0 0 8px 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .button { display: inline-block; background-color: #2563eb; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; margin: 20px 0; }
        .footer { text-align: center; padding: 20px; color: #64748b; font-size: 12px; }
        .warning { background-color: #fef3c7; padding: 15px; border-radius: 6px; margin: 15px 0; border-left: 4px solid #f59e0b; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>PDF Brasil</h1>
        </div>
        <div class="content">
            <h2>Redefinição de Senha</h2>
            <p>Olá, {{.Name}}!</p>
            <p>Recebemos uma solicitação para redefinir a senha da sua conta no PDF Brasil.</p>

            <center>
                <a href="{{.ResetURL}}" class="button">Redefinir Minha Senha</a>
            </center>

            <div class="warning">
                <strong>Atenção:</strong> Este link expira em 1 hora. Se você não solicitou a redefinição de senha, ignore este e-mail.
            </div>

            <p>Se o botão não funcionar, copie e cole o link abaixo no seu navegador:</p>
            <p style="word-break: break-all; color: #2563eb;">{{.ResetURL}}</p>
        </div>
        <div class="footer">
            <p>PDF Brasil - Ferramentas PDF Online</p>
            <p><a href="https://pdfbrasil.com.br">www.pdfbrasil.com.br</a></p>
            <p>Este é um e-mail automático, por favor não responda.</p>
        </div>
    </div>
</body>
</html>
`

const paymentConfirmedTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; margin: 0; padding: 0; background-color: #f8fafc; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #22c55e; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .header h1 { color: white; margin: 0; font-size: 24px; }
        .content { background-color: white; padding: 30px; border-radius: 0 0 8px 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .button { display: inline-block; background-color: #2563eb; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; margin: 20px 0; }
        .footer { text-align: center; padding: 20px; color: #64748b; font-size: 12px; }
        .receipt { background-color: #f0fdf4; padding: 20px; border-radius: 6px; margin: 15px 0; border: 1px solid #86efac; }
        .receipt-row { display: flex; justify-content: space-between; padding: 8px 0; border-bottom: 1px solid #d1fae5; }
        .receipt-row:last-child { border-bottom: none; font-weight: bold; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>✓ Pagamento Confirmado</h1>
        </div>
        <div class="content">
            <h2>Obrigado, {{.Name}}!</h2>
            <p>Seu pagamento foi processado com sucesso. Sua assinatura Premium já está ativa!</p>

            <div class="receipt">
                <div class="receipt-row">
                    <span>Plano:</span>
                    <span>{{.Plan}}</span>
                </div>
                <div class="receipt-row">
                    <span>Forma de Pagamento:</span>
                    <span>{{.PaymentMethod}}</span>
                </div>
                <div class="receipt-row">
                    <span>Valor:</span>
                    <span>{{.Amount}}</span>
                </div>
            </div>

            <p>Agora você tem acesso completo a todas as ferramentas do PDF Brasil:</p>
            <ul>
                <li>Operações ilimitadas</li>
                <li>Arquivos de até 100 MB</li>
                <li>50 arquivos por operação</li>
                <li>Processamento prioritário</li>
                <li>OCR, assinatura digital e muito mais</li>
            </ul>

            <center>
                <a href="{{.DashboardURL}}" class="button">Acessar Minha Conta</a>
            </center>
        </div>
        <div class="footer">
            <p>PDF Brasil - Ferramentas PDF Online</p>
            <p><a href="https://pdfbrasil.com.br">www.pdfbrasil.com.br</a></p>
            <p>Este é um e-mail automático, por favor não responda.</p>
        </div>
    </div>
</body>
</html>
`

const subscriptionCanceledTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; margin: 0; padding: 0; background-color: #f8fafc; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #64748b; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .header h1 { color: white; margin: 0; font-size: 24px; }
        .content { background-color: white; padding: 30px; border-radius: 0 0 8px 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .button { display: inline-block; background-color: #2563eb; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; margin: 20px 0; }
        .footer { text-align: center; padding: 20px; color: #64748b; font-size: 12px; }
        .info { background-color: #f1f5f9; padding: 15px; border-radius: 6px; margin: 15px 0; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Assinatura Cancelada</h1>
        </div>
        <div class="content">
            <h2>Olá, {{.Name}}</h2>
            <p>Confirmamos o cancelamento da sua assinatura Premium no PDF Brasil.</p>

            <div class="info">
                <p><strong>Importante:</strong> Você ainda pode usar os recursos Premium até <strong>{{.ExpiresAt}}</strong>.</p>
            </div>

            <p>Após essa data, sua conta voltará ao plano gratuito com as seguintes limitações:</p>
            <ul>
                <li>5 operações por dia</li>
                <li>Arquivos de até 15 MB</li>
                <li>3 arquivos por operação</li>
            </ul>

            <p>Sentimos sua falta! Se mudar de ideia, você pode reativar sua assinatura a qualquer momento.</p>

            <center>
                <a href="{{.BaseURL}}/subscription" class="button">Reativar Premium</a>
            </center>
        </div>
        <div class="footer">
            <p>PDF Brasil - Ferramentas PDF Online</p>
            <p><a href="https://pdfbrasil.com.br">www.pdfbrasil.com.br</a></p>
            <p>Este é um e-mail automático, por favor não responda.</p>
        </div>
    </div>
</body>
</html>
`

const paymentFailedTemplate = `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; margin: 0; padding: 0; background-color: #f8fafc; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #ef4444; padding: 20px; text-align: center; border-radius: 8px 8px 0 0; }
        .header h1 { color: white; margin: 0; font-size: 24px; }
        .content { background-color: white; padding: 30px; border-radius: 0 0 8px 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .button { display: inline-block; background-color: #2563eb; color: white; padding: 12px 24px; text-decoration: none; border-radius: 6px; margin: 20px 0; }
        .footer { text-align: center; padding: 20px; color: #64748b; font-size: 12px; }
        .warning { background-color: #fef2f2; padding: 15px; border-radius: 6px; margin: 15px 0; border-left: 4px solid #ef4444; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Problema com Pagamento</h1>
        </div>
        <div class="content">
            <h2>Olá, {{.Name}}</h2>
            <p>Infelizmente, não conseguimos processar seu último pagamento.</p>

            <div class="warning">
                <strong>Sua assinatura Premium pode ser suspensa</strong> se o pagamento não for regularizado em breve.
            </div>

            <p>Isso pode ter acontecido por diversos motivos:</p>
            <ul>
                <li>Cartão expirado ou bloqueado</li>
                <li>Saldo insuficiente</li>
                <li>Dados de pagamento incorretos</li>
            </ul>

            <p>Por favor, atualize suas informações de pagamento para continuar aproveitando todos os benefícios Premium.</p>

            <center>
                <a href="{{.RetryURL}}" class="button">Atualizar Pagamento</a>
            </center>

            <p style="font-size: 14px; color: #64748b;">
                Se precisar de ajuda, entre em contato: <a href="{{.SupportURL}}">suporte@pdfbrasil.com.br</a>
            </p>
        </div>
        <div class="footer">
            <p>PDF Brasil - Ferramentas PDF Online</p>
            <p><a href="https://pdfbrasil.com.br">www.pdfbrasil.com.br</a></p>
            <p>Este é um e-mail automático, por favor não responda.</p>
        </div>
    </div>
</body>
</html>
`

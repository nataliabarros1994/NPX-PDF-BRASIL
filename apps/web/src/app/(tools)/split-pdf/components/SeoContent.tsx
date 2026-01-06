// app/(tools)/split-pdf/components/SeoContent.tsx

import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '@/components/ui/accordion';

export function SeoContent() {
  return (
    <div className="mt-16 max-w-4xl mx-auto">
      {/* Como funciona */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Como dividir PDF online</h2>
        <div className="grid md:grid-cols-3 gap-6">
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">1</span>
            </div>
            <h3 className="font-semibold mb-2">Envie seu PDF</h3>
            <p className="text-sm text-muted-foreground">
              Arraste o arquivo ou clique para selecionar
            </p>
          </div>
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">2</span>
            </div>
            <h3 className="font-semibold mb-2">Escolha o modo</h3>
            <p className="text-sm text-muted-foreground">
              Divida por paginas, intervalos ou quantidade
            </p>
          </div>
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">3</span>
            </div>
            <h3 className="font-semibold mb-2">Baixe os arquivos</h3>
            <p className="text-sm text-muted-foreground">
              Receba um ZIP com todos os PDFs separados
            </p>
          </div>
        </div>
      </section>

      {/* Modos de divisao */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Modos de divisao</h2>
        <div className="space-y-4">
          <div className="p-4 border rounded-lg">
            <h3 className="font-semibold mb-2">Paginas individuais</h3>
            <p className="text-muted-foreground">
              Cada pagina do PDF se torna um arquivo separado. Ideal para
              documentos com varias paginas independentes.
            </p>
          </div>
          <div className="p-4 border rounded-lg">
            <h3 className="font-semibold mb-2">Intervalos personalizados</h3>
            <p className="text-muted-foreground">
              Especifique exatamente quais paginas incluir em cada arquivo.
              Use formatos como &quot;1-3, 5, 7-10&quot; para controle total.
            </p>
          </div>
          <div className="p-4 border rounded-lg">
            <h3 className="font-semibold mb-2">Dividir a cada N paginas</h3>
            <p className="text-muted-foreground">
              Divida automaticamente o PDF em partes iguais. Util para
              documentos longos que precisam ser divididos uniformemente.
            </p>
          </div>
        </div>
      </section>

      {/* FAQ */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Perguntas frequentes</h2>
        <Accordion type="single" collapsible className="w-full">
          <AccordionItem value="item-1">
            <AccordionTrigger>Como divido um PDF em paginas especificas?</AccordionTrigger>
            <AccordionContent>
              Selecione o modo &quot;Dividir por intervalos&quot; e especifique as paginas
              desejadas. Por exemplo, digite &quot;1-3, 5, 7-10&quot; para criar tres
              arquivos: um com as paginas 1-3, outro com a pagina 5, e outro
              com as paginas 7-10.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-2">
            <AccordionTrigger>O que acontece com PDFs protegidos por senha?</AccordionTrigger>
            <AccordionContent>
              PDFs protegidos por senha precisam ser desbloqueados primeiro.
              Use nossa ferramenta &quot;Desbloquear PDF&quot; antes de dividir o arquivo.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-3">
            <AccordionTrigger>Qual o tamanho maximo de arquivo?</AccordionTrigger>
            <AccordionContent>
              Usuarios gratuitos podem enviar PDFs de ate 15 MB. Usuarios Premium
              podem enviar arquivos de ate 100 MB.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-4">
            <AccordionTrigger>Os arquivos sao seguros?</AccordionTrigger>
            <AccordionContent>
              Sim! Todos os arquivos sao processados com criptografia SSL e
              deletados automaticamente apos 1 hora. Nao armazenamos seus
              documentos permanentemente.
            </AccordionContent>
          </AccordionItem>
        </Accordion>
      </section>

      {/* Vantagens */}
      <section>
        <h2 className="text-2xl font-bold mb-6">Por que usar o PDF Brasil?</h2>
        <div className="grid md:grid-cols-2 gap-4">
          <div className="flex items-start gap-3">
            <div className="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span className="text-green-600 text-sm">&#10003;</span>
            </div>
            <div>
              <h3 className="font-semibold">100% Gratuito</h3>
              <p className="text-sm text-muted-foreground">
                Divida ate 5 PDFs por dia sem pagar nada
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <div className="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span className="text-green-600 text-sm">&#10003;</span>
            </div>
            <div>
              <h3 className="font-semibold">Sem instalacao</h3>
              <p className="text-sm text-muted-foreground">
                Funciona direto no navegador, em qualquer dispositivo
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <div className="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span className="text-green-600 text-sm">&#10003;</span>
            </div>
            <div>
              <h3 className="font-semibold">Processamento rapido</h3>
              <p className="text-sm text-muted-foreground">
                Arquivos processados em segundos
              </p>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <div className="w-6 h-6 bg-green-100 rounded-full flex items-center justify-center flex-shrink-0 mt-0.5">
              <span className="text-green-600 text-sm">&#10003;</span>
            </div>
            <div>
              <h3 className="font-semibold">Feito para brasileiros</h3>
              <p className="text-sm text-muted-foreground">
                Interface em portugues, suporte local
              </p>
            </div>
          </div>
        </div>
      </section>
    </div>
  );
}

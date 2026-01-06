// app/(tools)/rotate-pdf/components/SeoContent.tsx

import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from '@/components/ui/accordion';

export function SeoContent() {
  return (
    <div className="mt-16 max-w-4xl mx-auto">
      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Como rotacionar PDF online</h2>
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
            <h3 className="font-semibold mb-2">Escolha o angulo</h3>
            <p className="text-sm text-muted-foreground">
              90, 180 ou 270 graus
            </p>
          </div>
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">3</span>
            </div>
            <h3 className="font-semibold mb-2">Baixe o arquivo</h3>
            <p className="text-sm text-muted-foreground">
              PDF rotacionado pronto para uso
            </p>
          </div>
        </div>
      </section>

      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Perguntas frequentes</h2>
        <Accordion type="single" collapsible className="w-full">
          <AccordionItem value="item-1">
            <AccordionTrigger>Posso rotacionar paginas especificas?</AccordionTrigger>
            <AccordionContent>
              No momento, a rotacao e aplicada a todas as paginas do PDF.
              Para rotacionar paginas especificas, use nossa ferramenta
              &quot;Organizar PDF&quot; que permite editar paginas individualmente.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-2">
            <AccordionTrigger>Qual a diferenca entre 90 e 270 graus?</AccordionTrigger>
            <AccordionContent>
              90 graus gira no sentido horario (para a direita), enquanto
              270 graus gira no sentido anti-horario (para a esquerda).
              180 graus inverte o documento completamente.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-3">
            <AccordionTrigger>A rotacao afeta a qualidade do PDF?</AccordionTrigger>
            <AccordionContent>
              Nao! A rotacao e feita de forma nativa no PDF, sem
              reprocessamento das imagens ou texto. A qualidade
              permanece identica ao original.
            </AccordionContent>
          </AccordionItem>
        </Accordion>
      </section>
    </div>
  );
}

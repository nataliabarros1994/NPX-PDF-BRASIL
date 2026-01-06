// app/(tools)/jpg-to-pdf/components/SeoContent.tsx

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
        <h2 className="text-2xl font-bold mb-6">Como converter imagens para PDF</h2>
        <div className="grid md:grid-cols-3 gap-6">
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">1</span>
            </div>
            <h3 className="font-semibold mb-2">Envie suas imagens</h3>
            <p className="text-sm text-muted-foreground">
              Arraste ou selecione ate 50 imagens
            </p>
          </div>
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">2</span>
            </div>
            <h3 className="font-semibold mb-2">Organize e configure</h3>
            <p className="text-sm text-muted-foreground">
              Reordene e escolha o tamanho da pagina
            </p>
          </div>
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">3</span>
            </div>
            <h3 className="font-semibold mb-2">Baixe o PDF</h3>
            <p className="text-sm text-muted-foreground">
              PDF criado com todas as imagens
            </p>
          </div>
        </div>
      </section>

      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Formatos suportados</h2>
        <div className="grid grid-cols-2 md:grid-cols-5 gap-3">
          {['JPG/JPEG', 'PNG', 'WEBP', 'GIF', 'BMP'].map((format) => (
            <div key={format} className="p-3 border rounded-lg text-center">
              <p className="font-semibold">{format}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Perguntas frequentes</h2>
        <Accordion type="single" collapsible className="w-full">
          <AccordionItem value="item-1">
            <AccordionTrigger>Posso reordenar as imagens?</AccordionTrigger>
            <AccordionContent>
              Sim! Basta arrastar e soltar as imagens na ordem desejada
              antes de converter. A ordem das imagens sera a ordem das
              paginas no PDF final.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-2">
            <AccordionTrigger>Qual o limite de imagens?</AccordionTrigger>
            <AccordionContent>
              Usuarios gratuitos podem converter ate 3 imagens por operacao.
              Usuarios Premium podem converter ate 50 imagens de uma vez.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-3">
            <AccordionTrigger>Posso misturar diferentes formatos?</AccordionTrigger>
            <AccordionContent>
              Sim! Voce pode enviar JPG, PNG, WEBP e outros formatos na mesma
              conversao. Todas serao combinadas em um unico PDF.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-4">
            <AccordionTrigger>Qual tamanho de pagina devo usar?</AccordionTrigger>
            <AccordionContent>
              A4 e o padrao mais comum. Use &quot;Original&quot; se quiser manter
              as dimensoes exatas das imagens, ou &quot;Ajustar&quot; para que
              as imagens preencham toda a pagina.
            </AccordionContent>
          </AccordionItem>
        </Accordion>
      </section>
    </div>
  );
}

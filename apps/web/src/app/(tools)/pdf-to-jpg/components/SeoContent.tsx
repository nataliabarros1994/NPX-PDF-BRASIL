// app/(tools)/pdf-to-jpg/components/SeoContent.tsx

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
        <h2 className="text-2xl font-bold mb-6">Como converter PDF para imagem</h2>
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
            <h3 className="font-semibold mb-2">Escolha o formato</h3>
            <p className="text-sm text-muted-foreground">
              JPG ou PNG, e a qualidade desejada
            </p>
          </div>
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">3</span>
            </div>
            <h3 className="font-semibold mb-2">Baixe as imagens</h3>
            <p className="text-sm text-muted-foreground">
              Receba um ZIP com todas as paginas
            </p>
          </div>
        </div>
      </section>

      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">JPG vs PNG: Qual escolher?</h2>
        <div className="grid md:grid-cols-2 gap-4">
          <div className="p-4 border rounded-lg">
            <h3 className="font-semibold mb-2">JPG (JPEG)</h3>
            <ul className="text-sm text-muted-foreground space-y-1">
              <li>Arquivos menores</li>
              <li>Ideal para fotos e documentos com muitas cores</li>
              <li>Melhor para compartilhar online</li>
              <li>Nao suporta transparencia</li>
            </ul>
          </div>
          <div className="p-4 border rounded-lg">
            <h3 className="font-semibold mb-2">PNG</h3>
            <ul className="text-sm text-muted-foreground space-y-1">
              <li>Maior qualidade, sem perda</li>
              <li>Ideal para graficos e texto</li>
              <li>Suporta transparencia</li>
              <li>Arquivos maiores</li>
            </ul>
          </div>
        </div>
      </section>

      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Perguntas frequentes</h2>
        <Accordion type="single" collapsible className="w-full">
          <AccordionItem value="item-1">
            <AccordionTrigger>Cada pagina vira uma imagem separada?</AccordionTrigger>
            <AccordionContent>
              Sim! Cada pagina do PDF e convertida em uma imagem individual.
              Voce recebe um arquivo ZIP contendo todas as imagens.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-2">
            <AccordionTrigger>O que significa DPI?</AccordionTrigger>
            <AccordionContent>
              DPI (dots per inch) define a resolucao da imagem. 72 DPI e
              suficiente para telas, 150 DPI para uso geral, e 300 DPI
              para impressao de alta qualidade.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-3">
            <AccordionTrigger>Posso converter apenas algumas paginas?</AccordionTrigger>
            <AccordionContent>
              No momento, todas as paginas sao convertidas. Para selecionar
              paginas especificas, primeiro use nossa ferramenta &quot;Dividir PDF&quot;
              para extrair as paginas desejadas.
            </AccordionContent>
          </AccordionItem>
        </Accordion>
      </section>
    </div>
  );
}

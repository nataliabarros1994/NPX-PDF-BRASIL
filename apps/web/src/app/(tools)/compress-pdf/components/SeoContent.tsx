// app/(tools)/compress-pdf/components/SeoContent.tsx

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
        <h2 className="text-2xl font-bold mb-6">Como comprimir PDF online</h2>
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
            <h3 className="font-semibold mb-2">Escolha o nivel</h3>
            <p className="text-sm text-muted-foreground">
              Baixa, media ou alta compressao
            </p>
          </div>
          <div className="text-center p-6 bg-muted/50 rounded-lg">
            <div className="w-12 h-12 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
              <span className="text-xl font-bold text-primary">3</span>
            </div>
            <h3 className="font-semibold mb-2">Baixe o arquivo</h3>
            <p className="text-sm text-muted-foreground">
              PDF otimizado pronto para uso
            </p>
          </div>
        </div>
      </section>

      {/* Niveis de compressao */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Niveis de compressao</h2>
        <div className="space-y-4">
          <div className="p-4 border rounded-lg">
            <h3 className="font-semibold mb-2">Baixa compressao</h3>
            <p className="text-muted-foreground">
              Mantem a qualidade original das imagens. Reducao de 20-40%.
              Ideal para documentos com graficos detalhados ou fotos.
            </p>
          </div>
          <div className="p-4 border rounded-lg border-primary">
            <div className="flex items-center gap-2 mb-2">
              <h3 className="font-semibold">Media compressao</h3>
              <span className="text-xs bg-primary text-primary-foreground px-2 py-0.5 rounded">
                Recomendado
              </span>
            </div>
            <p className="text-muted-foreground">
              Equilibrio perfeito entre qualidade e tamanho. Reducao de 40-70%.
              Funciona bem para a maioria dos documentos.
            </p>
          </div>
          <div className="p-4 border rounded-lg">
            <h3 className="font-semibold mb-2">Alta compressao</h3>
            <p className="text-muted-foreground">
              Maxima reducao de tamanho. Reducao de 70-90%.
              Ideal quando o tamanho do arquivo e prioridade.
            </p>
          </div>
        </div>
      </section>

      {/* FAQ */}
      <section className="mb-12">
        <h2 className="text-2xl font-bold mb-6">Perguntas frequentes</h2>
        <Accordion type="single" collapsible className="w-full">
          <AccordionItem value="item-1">
            <AccordionTrigger>A compressao reduz a qualidade do PDF?</AccordionTrigger>
            <AccordionContent>
              Depende do nivel escolhido. Na compressao baixa, a qualidade e
              praticamente identica ao original. Na media e alta, pode haver
              alguma perda de qualidade nas imagens, mas o texto permanece
              nitido.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-2">
            <AccordionTrigger>Quanto posso reduzir o tamanho?</AccordionTrigger>
            <AccordionContent>
              A reducao varia de 20% a 90% dependendo do conteudo do PDF e do
              nivel de compressao. PDFs com muitas imagens de alta resolucao
              tendem a ter maior reducao.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-3">
            <AccordionTrigger>Posso comprimir PDFs protegidos?</AccordionTrigger>
            <AccordionContent>
              PDFs protegidos por senha precisam ser desbloqueados primeiro.
              Use nossa ferramenta &quot;Desbloquear PDF&quot; antes de comprimir.
            </AccordionContent>
          </AccordionItem>
          <AccordionItem value="item-4">
            <AccordionTrigger>O texto do PDF sera afetado?</AccordionTrigger>
            <AccordionContent>
              Nao! A compressao afeta principalmente as imagens. Texto, fontes
              e vetores permanecem com qualidade total em todos os niveis.
            </AccordionContent>
          </AccordionItem>
        </Accordion>
      </section>
    </div>
  );
}

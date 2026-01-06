import { Hero } from '@/components/marketing/Hero';
import { ToolsGrid } from '@/components/marketing/ToolsGrid';
import { PricingPreview } from '@/components/marketing/PricingPreview';

export default function HomePage() {
  return (
    <>
      <Hero />
      <ToolsGrid />
      <PricingPreview />
    </>
  );
}

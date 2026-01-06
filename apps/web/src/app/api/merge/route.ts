// app/api/merge/route.ts
// Mock API endpoint for development

import { NextRequest, NextResponse } from 'next/server';

export async function POST(request: NextRequest) {
  // Simular delay de processamento
  await new Promise((resolve) => setTimeout(resolve, 2000));

  // Mock de resposta de sucesso
  return NextResponse.json({
    success: true,
    fileUrl: '/api/download/mock-merged.pdf',
    fileName: `merged_${new Date().toISOString().slice(0, 10)}.pdf`,
    fileSize: 1024000,
    expiresAt: new Date(Date.now() + 3600000).toISOString(), // +1 hora
  });

  // Para testar erro, descomentar:
  // return NextResponse.json(
  //   { success: false, error: 'processing_failed' },
  //   { status: 500 }
  // );
}

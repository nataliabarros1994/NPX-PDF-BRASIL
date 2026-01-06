-- ===========================================
-- PDF Brasil - Add page_count to files table
-- ===========================================

-- Add page_count column to files table (for PDFs only)
ALTER TABLE files ADD COLUMN IF NOT EXISTS page_count INTEGER;

-- Add comment for clarity
COMMENT ON COLUMN files.page_count IS 'Number of pages in PDF files (NULL for non-PDF files)';

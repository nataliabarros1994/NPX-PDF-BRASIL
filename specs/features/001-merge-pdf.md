# Feature Specification: Merge PDF

## Metadata

| Field | Value |
|-------|-------|
| Feature ID | 001 |
| Feature Name | Merge PDF (Juntar PDF) |
| Author | Josué |
| Status | Approved |
| Created | 2025-12-24 |
| Updated | 2025-12-24 |

---

## 1. Overview

### 1.1 Summary
Allow users to combine multiple PDF files into a single PDF document. Users can upload multiple files, reorder them via drag-and-drop, and download the merged result.

### 1.2 Goals
- Enable users to merge up to 20 PDF files (50 for Premium)
- Provide drag-and-drop reordering
- Maintain original PDF quality
- Process quickly (< 30 seconds for typical use)

### 1.3 Non-Goals
- No page-level reordering (that's Organize PDF)
- No editing of PDF content
- No password-protected PDF support in MVP

---

## 2. User Stories

### 2.1 Primary User Story
```
As a user
I want to combine multiple PDF files into one
So that I can have a single document instead of many separate files
```

### 2.2 Additional User Stories
- As a user, I want to reorder files before merging so the final order is correct
- As a user, I want to see a preview of file names so I know what I'm merging
- As a user, I want to remove a file if I added it by mistake

---

## 3. Functional Requirements

### 3.1 Input
| Field | Type | Required | Constraints |
|-------|------|----------|-------------|
| files | File[] | Yes | Min 2, Max 20 (Free) / 50 (Premium) |
| order | int[] | No | Index positions for reordering |

**File constraints:**
- Type: application/pdf only
- Max size per file: 15MB (Free) / 100MB (Premium)
- Max total size: 50MB (Free) / 500MB (Premium)

### 3.2 Processing
1. Validate all files are valid PDFs
2. Upload files to temporary storage
3. Create job in database with status "queued"
4. Queue Asynq task for processing
5. Worker merges PDFs using pdfcpu in specified order
6. Save merged PDF to storage
7. Update job status to "completed"
8. Set file expiration (1h Free / 24h Premium)

### 3.3 Output
| Field | Type | Description |
|-------|------|-------------|
| merged.pdf | File | Single PDF containing all input files |
| fileSize | number | Size of resulting file in bytes |
| pageCount | number | Total pages in merged PDF |

---

## 4. UI/UX Design

### 4.1 Page Layout
```
┌─────────────────────────────────────────┐
│ Header                                   │
├─────────────────────────────────────────┤
│                                         │
│  ┌─────────────────────────────────┐    │
│  │      Juntar PDF                 │    │
│  │  Combine múltiplos PDFs em um   │    │
│  └─────────────────────────────────┘    │
│                                         │
│  ┌─────────────────────────────────┐    │
│  │                                 │    │
│  │     Drop Zone / File Picker     │    │
│  │     [+ Selecionar arquivos]     │    │
│  │                                 │    │
│  └─────────────────────────────────┘    │
│                                         │
│  ┌─────────────────────────────────┐    │
│  │ ☰ file1.pdf           5.2 MB ✕ │    │
│  │ ☰ file2.pdf           3.1 MB ✕ │    │
│  │ ☰ file3.pdf           8.7 MB ✕ │    │
│  └─────────────────────────────────┘    │
│                                         │
│      [     Juntar PDFs     ]            │
│                                         │
├─────────────────────────────────────────┤
│ Footer                                   │
└─────────────────────────────────────────┘
```

### 4.2 User Flow
1. User lands on /juntar-pdf
2. User drags files or clicks to select
3. Files appear in sortable list
4. User reorders files if needed (drag handles)
5. User removes unwanted files (X button)
6. User clicks "Juntar PDFs"
7. Progress indicator shows during processing
8. Download button appears on completion
9. Download automatically starts

### 4.3 UI Components Required
- [ ] FileUploader (existing)
- [ ] SortableFileList (with @dnd-kit)
- [ ] ProcessButton (existing)
- [ ] ProgressIndicator
- [ ] DownloadCard (existing)

---

## 5. API Design

### 5.1 Endpoints

**Upload file:**
```
POST /api/v1/files/upload
Content-Type: multipart/form-data
```

**Start merge:**
```
POST /api/v1/tools/merge
Content-Type: application/json
```

**Check job status:**
```
GET /api/v1/jobs/:id
```

**Download result:**
```
GET /api/v1/downloads/:id
```

### 5.2 Request Format (Merge)
```json
{
  "fileIds": ["file_abc123", "file_def456", "file_ghi789"],
  "order": [0, 1, 2]
}
```

### 5.3 Response Format (Job Created)
```json
{
  "success": true,
  "data": {
    "jobId": "job_xyz789",
    "status": "queued",
    "pollUrl": "/api/v1/jobs/job_xyz789"
  }
}
```

### 5.4 Response Format (Job Complete)
```json
{
  "success": true,
  "data": {
    "jobId": "job_xyz789",
    "status": "completed",
    "progress": 100,
    "downloadUrl": "/api/v1/downloads/file_merged123",
    "expiresAt": "2025-01-01T12:00:00Z",
    "result": {
      "fileName": "merged.pdf",
      "fileSize": 17023456,
      "pageCount": 45
    }
  }
}
```

---

## 6. Technical Implementation

### 6.1 Backend

**Library:** pdfcpu (Go)

**Processing logic:**
```go
// Merge files using pdfcpu
func MergePDFs(inputPaths []string, outputPath string) error {
    return api.MergeCreateFile(inputPaths, outputPath, false, nil)
}
```

**Error handling:**
- Invalid PDF: Return 400 with error code "INVALID_PDF"
- Corrupted PDF: Return 400 with error code "CORRUPTED_PDF"
- Processing timeout: Return 500 with error code "PROCESSING_TIMEOUT"

### 6.2 Frontend

**Components:**
- `MergePDFPage` - Main page component
- `SortableFileList` - Drag-and-drop file list

**State:**
```typescript
interface MergeState {
  files: PDFFile[];
  isProcessing: boolean;
  currentJob: Job | null;
  error: string | null;
}
```

**Hooks:**
- `useFileUpload` - Handle file uploads
- `useJobPolling` - Poll job status until complete

### 6.3 Database Changes

Uses existing tables:
- `files` - Store uploaded files
- `jobs` - Track merge job

No new tables required.

---

## 7. Edge Cases & Error Handling

| Scenario | Expected Behavior |
|----------|-------------------|
| < 2 files | Disable "Juntar" button, show hint |
| > 20 files (Free) | Show upgrade prompt |
| File too large | Show size limit error |
| Invalid file type | Show "Apenas arquivos PDF" error |
| Corrupted PDF | Show "Arquivo corrompido" error |
| Processing timeout | Show retry option |
| Network error | Show retry option |

---

## 8. Testing Requirements

### 8.1 Unit Tests (Backend)
- [ ] Merge 2 valid PDFs
- [ ] Merge 10 valid PDFs
- [ ] Reject invalid file type
- [ ] Respect file order
- [ ] Handle empty PDF
- [ ] Handle corrupted PDF

### 8.2 Unit Tests (Frontend)
- [ ] File upload adds to list
- [ ] Drag reorder updates order
- [ ] Remove file updates list
- [ ] Button disabled when < 2 files
- [ ] Progress updates correctly

### 8.3 Integration Tests
- [ ] Full merge flow with polling
- [ ] Download works after completion
- [ ] Error recovery works

### 8.4 E2E Tests
- [ ] Complete happy path
- [ ] File reordering
- [ ] Error handling

---

## 9. Success Metrics

| Metric | Target |
|--------|--------|
| Merge success rate | > 99% |
| Average processing time | < 10 seconds |
| User completion rate | > 80% |
| Jobs per day | 1,000 |

---

## 10. Rollout Plan

### 10.1 Phase 1 - Development (Week 1-2)
- [x] Spec approved
- [ ] Backend: File upload endpoint
- [ ] Backend: Merge endpoint + worker
- [ ] Frontend: Upload component
- [ ] Frontend: Sortable list
- [ ] Frontend: Processing flow

### 10.2 Phase 2 - Review (Week 2)
- [ ] Code review
- [ ] QA testing
- [ ] Fix issues

### 10.3 Phase 3 - Deploy (Week 2-3)
- [ ] Deploy to staging
- [ ] Smoke tests
- [ ] Deploy to production

---

## 11. Open Questions

- [x] File retention time? → 1h Free, 24h Premium
- [x] Max files per operation? → 20 Free, 50 Premium
- [ ] Should we show page count preview before merge?

---

## 12. Changelog

| Date | Author | Change |
|------|--------|--------|
| 2025-12-24 | Josué | Initial spec |

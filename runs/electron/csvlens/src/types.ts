export interface CsvDataset {
  filePath: string;
  fileName: string;
  fileSizeBytes: number;
  headers: string[];
  rows: string[][];
  numericColumns: boolean[];
  filterColumnIndex: number;
  filterValues: string[];
  parseMs: number;
}

export interface CsvExportRequest {
  rowIndices: number[];
  defaultFileName: string;
}

export interface CsvExportResult {
  canceled: boolean;
  filePath?: string;
  rowCount?: number;
}

export type SortDirection = 'asc' | 'desc';

export interface SortState {
  columnIndex: number;
  direction: SortDirection;
}

export interface CsvLensApi {
  loadInitialFile: () => Promise<CsvDataset | null>;
  openFileDialog: () => Promise<CsvDataset | null>;
  exportFilteredCsv: (req: CsvExportRequest) => Promise<CsvExportResult>;
}

declare global {
  interface Window {
    csvlens: CsvLensApi;
    __csvlensReady?: boolean;
    __csvlensDebug?: {
      getState: () => {
        totalRows: number;
        filteredRows: number;
        renderedRows: number;
        selectedFilteredPos: number;
        theme: string;
        sort: SortState | null;
        searchQuery: string;
        filterValue: string;
        firstVisibleRow: string[] | null;
        detailFieldCount: number;
      };
      resetFilters: () => void;
    };
  }
}

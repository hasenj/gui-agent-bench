import { invoke } from "@tauri-apps/api/core";
import { open, save } from "@tauri-apps/plugin-dialog";

export type SortDirection = "asc" | "desc";

export interface TableRow {
  filteredIndex: number;
  originalRow: number;
  cells: string[];
}

export interface TableMeta {
  filePath: string;
  fileName: string;
  headers: string[];
  numericCols: boolean[];
  totalRows: number;
  filteredRows: number;
  filterCol: number | null;
  filterColName: string | null;
  filterValues: string[];
  loadMs: number;
  initialRows: TableRow[];
}

export interface QueryParams {
  search: string;
  filterValue: string | null;
  sortCol: number | null;
  sortDir: SortDirection | null;
  initialLimit?: number;
}

export interface QueryResponse {
  totalRows: number;
  filteredRows: number;
  elapsedMs: number;
  initialRows: TableRow[];
}

export interface RowSlice {
  offset: number;
  totalFiltered: number;
  rows: TableRow[];
}

export interface DetailField {
  column: string;
  value: string;
  isNumeric: boolean;
}

export interface RowDetail {
  filteredIndex: number;
  originalRow: number;
  fields: DetailField[];
}

export interface ExportResult {
  path: string;
  rowsWritten: number;
}

export async function initDefaultFile(): Promise<TableMeta | null> {
  return invoke<TableMeta | null>("init_default_file");
}

export async function openCsvPath(path: string): Promise<TableMeta> {
  return invoke<TableMeta>("open_csv", { path });
}

export async function queryTable(params: QueryParams): Promise<QueryResponse> {
  return invoke<QueryResponse>("query_table", { params });
}

export async function getRows(offset: number, limit: number): Promise<RowSlice> {
  return invoke<RowSlice>("get_rows", { offset, limit });
}

export async function getRowDetail(
  filteredIndex: number,
): Promise<RowDetail | null> {
  return invoke<RowDetail | null>("get_row_detail", { filteredIndex });
}

export async function exportFilteredCsv(path: string): Promise<ExportResult> {
  return invoke<ExportResult>("export_filtered_csv", { path });
}

export async function pickOpenCsvFile(): Promise<string | null> {
  const selected = await open({
    title: "Open CSV File",
    multiple: false,
    directory: false,
    filters: [
      { name: "CSV Files", extensions: ["csv", "tsv", "txt"] },
      { name: "All Files", extensions: ["*"] },
    ],
  });
  if (typeof selected === "string") {
    return selected;
  }
  return null;
}

export async function pickSaveCsvFile(defaultName: string): Promise<string | null> {
  const selected = await save({
    title: "Export Filtered CSV",
    defaultPath: defaultName,
    filters: [{ name: "CSV Files", extensions: ["csv"] }],
  });
  return selected ?? null;
}

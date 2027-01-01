// Copyright (c) 2026 OpenDefender Contributors
// SPDX-License-Identifier: AGPL-3.0-only
//
// CSV export shared by every table. Client-side by design: it exports exactly
// what the user is looking at (their columns, in their order, filtered as shown),
// which is what "export the current view" has to mean to be trustworthy.

import type { Column } from './types';

// Spreadsheet formula injection: a cell starting with = + - @ is executed by
// Excel/Sheets on open, and a GRC export lands in an analyst's spreadsheet. An
// apostrophe in front makes the cell text.
//
// The start of our cell is not the only start of a cell. We separate with commas,
// but Excel splits on ";" in a French locale, and there a quote in the middle of a
// line protects nothing: what follows a ";", a tab or a line break (bare CR
// included) inside our cell can open a cell of its own. Quotes in between do not
// count, the reader drops them.
const CELL_START = /^(?=[\t\r]|"*[=+\-@])/;
const INNER_CELL_START = /([;\t\r\n])(?="*[=+\-@])/g;

const NEGATIVE_NUMBER = /^-\d+(?:[.,]\d+)?$/;

function escapeCell(value: unknown, columnIndex: number): string {
  if (value == null) return '';
  const s = String(value);
  // A plain negative number stays a number, except in the first column: split on
  // ";", the line `-5,2+cmd|…` is a single cell, and a formula.
  if (columnIndex > 0 && NEGATIVE_NUMBER.test(s)) return s.includes(',') ? `"${s}"` : s;
  const guarded = s.replace(INNER_CELL_START, "$1'").replace(CELL_START, "'");
  return /[",\r\n;]/.test(guarded) ? `"${guarded.replace(/"/g, '""')}"` : guarded;
}

function headerText<T>(col: Column<T>): string {
  if (col.headerLabel) return col.headerLabel;
  return typeof col.header === 'string' ? col.header : col.key;
}

function cellText<T>(col: Column<T>, row: T): string {
  if (col.exportValue) {
    const v = col.exportValue(row);
    return v == null ? '' : String(v);
  }
  if (col.sortValue) return String(col.sortValue(row));
  return '';
}

/** Builds the CSV text for the given rows and (visible, ordered) columns. */
export function buildCsv<T>(rows: T[], columns: Column<T>[]): string {
  const exportable = columns.filter((c) => c.exportValue || c.sortValue);
  const header = exportable.map((c, i) => escapeCell(headerText(c), i)).join(',');
  const body = rows.map((row) =>
    exportable.map((c, i) => escapeCell(cellText(c, row), i)).join(','),
  );
  return [header, ...body].join('\n');
}

/** Triggers a browser download of `content` as `filename`. */
export function downloadCsv(filename: string, content: string): void {
  // BOM so Excel opens accented French headers correctly.
  const BOM = '\uFEFF';
  const blob = new Blob([`${BOM}${content}`], { type: 'text/csv;charset=utf-8' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.rel = 'noopener';
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

export function exportRowsToCsv<T>(filename: string, rows: T[], columns: Column<T>[]): void {
  downloadCsv(filename, buildCsv(rows, columns));
}

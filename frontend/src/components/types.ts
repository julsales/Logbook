export type Theme = 'dark' | 'light';

export type NoteSummary = {
  id: number;
  title: string;
  preview: string;
  updatedAt: string;
  source: string;
  sourcePath: string;
  contentHash: string;
  fileStatus: string;
};

export function isWritableFileStatus(status: string | undefined): boolean {
  return !status || status === 'ok';
}

export type Note = {
  id: number;
  title: string;
  bodyMarkdown: string;
  source: string;
  sourcePath: string;
  contentHash: string;
  fileStatus: string;
  createdAt: string;
  updatedAt: string;
};

export type Tag = {
  id: number;
  name: string;
  createdAt: string;
};

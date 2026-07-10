import {renderMarkdown} from './renderMarkdown';

type MarkdownViewProps = {
  markdown: string;
};

export function MarkdownView({markdown}: MarkdownViewProps) {
  const html = renderMarkdown(markdown);
  return (
    <div
      className="markdown-body"
      dangerouslySetInnerHTML={{__html: html}}
    />
  );
}

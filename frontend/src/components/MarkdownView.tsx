import {handleExternalLinkEvent} from '../lib/externalLinks';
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
      onClick={(event) => handleExternalLinkEvent(event.nativeEvent)}
      onAuxClick={(event) => handleExternalLinkEvent(event.nativeEvent)}
      onContextMenu={(event) => handleExternalLinkEvent(event.nativeEvent)}
    />
  );
}

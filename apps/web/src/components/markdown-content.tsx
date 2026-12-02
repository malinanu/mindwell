import React from 'react';

function renderInline(text: string): React.ReactNode[] {
  const nodes: React.ReactNode[] = [];
  const pattern = /(\*\*[^*]+\*\*|\*[^*]+\*|`[^`]+`|\[[^\]]+\]\([^)]+\))/g;
  let lastIndex = 0;
  let match: RegExpExecArray | null;
  let key = 0;

  while ((match = pattern.exec(text)) !== null) {
    if (match.index > lastIndex) {
      nodes.push(text.slice(lastIndex, match.index));
    }
    const token = match[0];
    if (token.startsWith('**') && token.endsWith('**')) {
      nodes.push(
        <strong key={key++} className="font-semibold text-[#1C2526]">
          {token.slice(2, -2)}
        </strong>,
      );
    } else if (token.startsWith('*') && token.endsWith('*')) {
      nodes.push(<em key={key++}>{token.slice(1, -1)}</em>);
    } else if (token.startsWith('`') && token.endsWith('`')) {
      nodes.push(
        <code key={key++} className="rounded bg-[#F1EFEA] px-1.5 py-0.5 font-mono text-xs text-[#1C2526]">
          {token.slice(1, -1)}
        </code>,
      );
    } else if (token.startsWith('[')) {
      const linkMatch = /^\[([^\]]+)\]\(([^)]+)\)$/.exec(token);
      if (linkMatch) {
        const [, label, href] = linkMatch;
        const safeHref =
          href.startsWith('https://') ||
          href.startsWith('http://') ||
          (href.startsWith('/') && !href.startsWith('//'))
            ? href
            : '#';
        nodes.push(
          <a
            key={key++}
            href={safeHref}
            rel={safeHref.startsWith('http') ? 'noopener noreferrer' : undefined}
            className="font-medium text-[#164E47] underline underline-offset-4 hover:text-[#123E38]"
          >
            {label}
          </a>,
        );
      } else {
        nodes.push(token);
      }
    }
    lastIndex = match.index + token.length;
  }

  if (lastIndex < text.length) {
    nodes.push(text.slice(lastIndex));
  }
  return nodes;
}

export function MarkdownContent({ content }: { content: string }) {
  const lines = content.replace(/\r\n/g, '\n').split('\n');
  const blocks: React.ReactNode[] = [];
  let listItems: string[] = [];
  let orderedItems: string[] = [];
  let key = 0;

  const flushLists = () => {
    if (listItems.length > 0) {
      blocks.push(
        <ul key={key++} className="list-disc space-y-1.5 pl-5 text-base leading-relaxed text-[#4A5759]">
          {listItems.map((item, idx) => (
            <li key={idx}>{renderInline(item)}</li>
          ))}
        </ul>,
      );
      listItems = [];
    }
    if (orderedItems.length > 0) {
      blocks.push(
        <ol key={key++} className="list-decimal space-y-1.5 pl-5 text-base leading-relaxed text-[#4A5759]">
          {orderedItems.map((item, idx) => (
            <li key={idx}>{renderInline(item)}</li>
          ))}
        </ol>,
      );
      orderedItems = [];
    }
  };

  for (const rawLine of lines) {
    const line = rawLine.trim();
    if (!line) {
      flushLists();
      continue;
    }
    if (line === '---' || line === '***') {
      flushLists();
      blocks.push(<hr key={key++} className="border-[#E2DDD4]" />);
      continue;
    }
    if (line.startsWith('### ')) {
      flushLists();
      blocks.push(
        <h3 key={key++} className="pt-2 text-lg font-semibold tracking-tight text-[#1C2526]">
          {renderInline(line.slice(4))}
        </h3>,
      );
      continue;
    }
    if (line.startsWith('## ')) {
      flushLists();
      blocks.push(
        <h2 key={key++} className="pt-3 text-xl font-semibold tracking-tight text-[#1C2526]">
          {renderInline(line.slice(3))}
        </h2>,
      );
      continue;
    }
    if (line.startsWith('# ')) {
      flushLists();
      blocks.push(
        <h1 key={key++} className="pt-2 text-2xl font-semibold tracking-tight text-[#1C2526]">
          {renderInline(line.slice(2))}
        </h1>,
      );
      continue;
    }
    if (line.startsWith('> ')) {
      flushLists();
      blocks.push(
        <blockquote
          key={key++}
          className="border-l-2 border-[#164E47] pl-4 text-base italic leading-relaxed text-[#4A5759]"
        >
          {renderInline(line.slice(2))}
        </blockquote>,
      );
      continue;
    }
    if (line.startsWith('- ') || line.startsWith('* ')) {
      if (orderedItems.length > 0) flushLists();
      listItems.push(line.slice(2));
      continue;
    }
    const olMatch = /^\d+\.\s+(.*)$/.exec(line);
    if (olMatch) {
      if (listItems.length > 0) flushLists();
      orderedItems.push(olMatch[1]);
      continue;
    }
    flushLists();
    blocks.push(
      <p key={key++} className="text-base leading-relaxed text-[#4A5759]">
        {renderInline(line)}
      </p>,
    );
  }
  flushLists();

  return <div className="space-y-4">{blocks}</div>;
}

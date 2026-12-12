import { Marked, Renderer } from 'marked';

interface Props {
  text: string;
  className?: string;
  inline?: boolean;
}

const renderer = new Renderer();
renderer.link = function (token) {
  return Renderer.prototype.link.call(this, token).replace(/^<a /, '<a target="_blank" rel="noopener" ');
};

const marked = new Marked({ renderer, gfm: true, breaks: true });

export function Markdown({ text, className, inline }: Props) {
  const Tag = inline ? 'span' : 'div';
  const html = inline ? marked.parseInline(text, { async: false }) : marked.parse(text, { async: false });
  const classes = inline ? 'pr-markdown' : 'pr-markdown prose prose-sm max-w-none';
  return <Tag className={className ? `${classes} ${className}` : classes} dangerouslySetInnerHTML={{ __html: html }} />;
}

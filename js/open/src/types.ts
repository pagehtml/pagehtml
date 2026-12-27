// What this package gives and takes. The build puts this file, as it is, at the head of index.d.ts, so it imports nothing.

// ---- Reading ----------------------------------------------------------------------------

/** A stretch of text of one look. */
export interface Piece {
  text: string;
  bold?: true;
  italic?: true;
  /** The address of a link, as HTML reads it. */
  link?: string;
  /** False: a reader may not open this address (rule link-open), and shows only the text. */
  opens?: boolean;
  /** It calls the note with this `id`. */
  call?: string;
  /** It is an image, and `text` is what is said in place of it. */
  image?: { src: string; alt: string };
}
export interface Paragraph {
  /** To name it in a change. Good for this opened document only, and not kept in the file. */
  id: number;
  /** What is seen, with "\n" for an end of a line. An image is its `alt`. */
  text: string;
  pieces: Piece[];
  /** From 1 to 6, when it is a heading. */
  heading?: number;
  direction: 'rtl' | 'ltr';
  /** Its lasting name in the file (`data-pagehtml-block`). */
  name?: string;
  /** Where it is in a table: `table` counts from 0 through the document. */
  cell?: { table: number; row: number; column: number };
}
export interface Note {
  /** The `id` in the file. */
  id: string;
  paragraphs: Paragraph[];
  /** The text of its first call, such as "1". Missing: nothing calls it. */
  call?: string;
}
/** An opened file. */
export interface PageHTML {
  /** Null: the file does not say one, or says it wrongly. Such a file is for reading only. */
  readonly edition: number | null;
  readonly title: string;
  /** Of the `html` element. Empty when it says none. */
  readonly language: string;
  /** The text in its order, without the notes. */
  readonly paragraphs: Paragraph[];
  readonly notes: Note[];
  /** Text of the file that is not shown. */
  readonly hidden: string[];
  /** Why this file must not be written over. Empty: it may be. */
  readonly locked: string[];
  /** Whether the file carries a program that shows it as pages. A changed file is saved without it, since its pages are no longer right. */
  readonly renderer: boolean;
  /** Put other text in place of `find`, at the first place it is seen in the paragraph. It takes the look of the text it replaces. */
  replace(paragraph: number, find: string, text: string): void;
  /** A new paragraph after this one, like it. After a heading it is a plain paragraph. Gives its `id`. */
  insertAfter(paragraph: number, text: string): number;
  /** Take a paragraph out. One that calls a note is refused. */
  remove(paragraph: number): void;
  /** The file with the changes. All that this package does not know stays in it. Throws LockedError. */
  save(): string;
}

// ---- Writing ----------------------------------------------------------------------------

/** Text with something about it. */
export interface Styled {
  text: string;
  bold?: boolean;
  italic?: boolean;
  underline?: boolean;
  strike?: boolean;
  raised?: boolean;
  lowered?: boolean;
  /** `https:`, `http:`, `mailto:` or `tel:`, or `#` and the `id` of a block. */
  link?: string;
  /** When it is not that of the text around it. */
  language?: string;
  direction?: 'rtl' | 'ltr';
}
/** A footnote, at the place that calls it. It is numbered by its place. */
export interface NewNote { note: Text }
/** "\n" in a text is an end of a line. */
export type Text = string | (string | Styled | NewNote)[];

interface Common {
  /** For links to it. */
  id?: string;
  language?: string;
  direction?: 'rtl' | 'ltr';
  /** It starts a page. */
  newPage?: boolean;
}
export interface HeadingBlock extends Common { heading: 1 | 2 | 3 | 4 | 5 | 6; text: Text }
export interface ParagraphBlock extends Common { text: Text; align?: 'start' | 'end' | 'center' | 'justify' }
export interface ListBlock extends Common { list: 'bulleted' | 'numbered'; start?: number; items: (Text | { text: Text; list: ListBlock })[] }
export interface QuoteBlock extends Common { quote: Text[] }
export interface ImageBlock extends Common {
  /** The bytes of a PNG or a JPEG. */
  image: Uint8Array;
  /** What the image says. Empty when it only decorates. */
  alt: string;
  /** Such as "60mm". */
  width?: string;
  caption?: Text;
}
export interface TableBlock extends Common { table: Text[][]; /** How many rows from the top are its head, and come again on every page. */ head?: number; caption?: Text }
export type Block = HeadingBlock | ParagraphBlock | ListBlock | QuoteBlock | ImageBlock | TableBlock;

export interface NewFont {
  family: string;
  /** The bytes of a WOFF2, WOFF or TrueType file. */
  data: Uint8Array;
  weight?: number;
  italic?: boolean;
}
export interface NewDocument {
  title: string;
  /** Such as "en" or "he". */
  language: string;
  /** Without it, by the language. */
  direction?: 'rtl' | 'ltr';
  page?: {
    /** "A4" (the default), "A5", "letter" and the like, or two lengths, such as "148mm 210mm". */
    size?: string;
    /** One to four lengths, such as "20mm". */
    margin?: string;
    /** The number of the page at the bottom. */
    numbers?: boolean;
  };
  /** The size of the text, such as "11pt". */
  textSize?: string;
  lineHeight?: number;
  /** Fonts to put in the file. The first family is that of the text, and the next ones are for what it does not have. Then every character has to be in one of them. */
  fonts?: NewFont[];
  blocks: Block[];
}

// ---- Checking ---------------------------------------------------------------------------

/** One thing that is not as the standard says. */
export interface Finding {
  /** The rule, by its id: https://pagehtml.org/1/core/#<id>. */
  rule: string;
  /** The module whose rule it is, at https://pagehtml.org/1/<module>/#<id>. None: of the core. */
  module?: string;
  /** A rule that is broken, or a recommendation that is not followed. */
  level: 'error' | 'advice';
  what: string;
  /** From 1. */
  line: number;
  column: number;
  /** Characters before it. */
  offset: number;
  /** How many there are at this place. */
  count: number;
}
export interface CheckOptions {
  /** The name of the file, to check that too. */
  name?: string;
  /** Hold it to what a file for others is: every character that is drawn is in a font of the file. */
  sealed?: boolean;
}
export interface Report {
  /** No rule is broken. Advice does not count. */
  valid: boolean;
  findings: Finding[];
  /** Rules for a writer that no program can check in this file, or that were not asked for. */
  untested: string[];
  /** Fonts that could not be read, so their rules were not checked. */
  unread: { family: string; why: string }[];
}

// ---- What the package exports --------------------------------------------------------------

export interface Api {
  /** Open a file: its bytes, or its text. Runs nothing in it. */
  open(file: Uint8Array | string): PageHTML;
  /** Make a file. It is valid, or InvalidError says what is not. */
  write(document: NewDocument): string;
  /** Check a file: its bytes, or its text. */
  check(file: Uint8Array | string, options?: CheckOptions): Report;
}

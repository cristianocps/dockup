import { useMemo } from 'react';
import CodeMirror from '@uiw/react-codemirror';
import { yaml } from '@codemirror/lang-yaml';
import { StreamLanguage } from '@codemirror/language';
import { oneDark } from '@codemirror/theme-one-dark';
import { EditorView } from '@codemirror/view';
import { tags } from '@lezer/highlight';
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language';

// Custom theme that matches our dashboard dark mode
const customTheme = EditorView.theme({
  '&': {
    backgroundColor: 'transparent',
    fontSize: '13px',
  },
  '.cm-content': {
    fontFamily: '"JetBrains Mono", "Fira Code", "Cascadia Code", Consolas, monospace',
    padding: '16px 0',
  },
  '.cm-line': {
    padding: '0 16px',
  },
  '.cm-gutters': {
    backgroundColor: 'transparent',
    borderRight: '1px solid #334155',
    color: '#475569',
    paddingLeft: '8px',
  },
  '.cm-gutter': {
    minWidth: '40px',
  },
  '.cm-activeLineGutter': {
    backgroundColor: 'rgba(30, 41, 59, 0.5)',
    color: '#94a3b8',
  },
  '.cm-activeLine': {
    backgroundColor: 'rgba(30, 41, 59, 0.3)',
  },
  '.cm-cursor': {
    borderLeftColor: '#22d3ee',
  },
  '.cm-selectionBackground': {
    backgroundColor: 'rgba(34, 211, 238, 0.2) !important',
  },
  '&.cm-focused .cm-selectionBackground': {
    backgroundColor: 'rgba(34, 211, 238, 0.25) !important',
  },
  '.cm-matchingBracket': {
    backgroundColor: 'rgba(34, 211, 238, 0.3)',
    outline: '1px solid rgba(34, 211, 238, 0.5)',
  },
  '.cm-searchMatch': {
    backgroundColor: 'rgba(251, 191, 36, 0.3)',
  },
  '.cm-searchMatch.cm-searchMatch-selected': {
    backgroundColor: 'rgba(251, 191, 36, 0.5)',
  },
});

// Custom syntax highlighting
const customHighlighting = HighlightStyle.define([
  { tag: tags.keyword, color: '#c678dd' },
  { tag: tags.operator, color: '#56b6c2' },
  { tag: tags.special(tags.variableName), color: '#e06c75' },
  { tag: tags.typeName, color: '#e5c07b' },
  { tag: tags.atom, color: '#d19a66' },
  { tag: tags.number, color: '#d19a66' },
  { tag: tags.definition(tags.variableName), color: '#22d3ee' },
  { tag: tags.string, color: '#98c379' },
  { tag: tags.special(tags.string), color: '#56b6c2' },
  { tag: tags.comment, color: '#5c6370', fontStyle: 'italic' },
  { tag: tags.variableName, color: '#e06c75' },
  { tag: tags.punctuation, color: '#abb2bf' },
  { tag: tags.propertyName, color: '#22d3ee' },
  { tag: tags.bool, color: '#d19a66' },
  { tag: tags.null, color: '#d19a66' },
]);

// Custom .env file language definition
const envLanguage = StreamLanguage.define({
  name: 'env',
  token(stream) {
    // Skip whitespace at start
    if (stream.eatSpace()) return null;

    // Comments
    if (stream.match('#')) {
      stream.skipToEnd();
      return 'comment';
    }

    // Check for KEY=value pattern
    if (stream.sol()) {
      // Match the key part
      const keyMatch = stream.match(/^[A-Z_][A-Z0-9_]*/i);
      if (keyMatch) {
        // Check if followed by =
        if (stream.peek() === '=') {
          return 'propertyName';
        }
      }
    }

    // Equals sign
    if (stream.eat('=')) {
      return 'operator';
    }

    // Value part - quoted strings
    if (stream.match(/^"[^"]*"/)) {
      return 'string';
    }
    if (stream.match(/^'[^']*'/)) {
      return 'string';
    }

    // Value part - variable references ${VAR}
    if (stream.match(/^\$\{[^}]+\}/)) {
      return 'variableName';
    }

    // Value part - simple variable $VAR
    if (stream.match(/^\$[A-Z_][A-Z0-9_]*/i)) {
      return 'variableName';
    }

    // Numbers
    if (stream.match(/^-?\d+\.?\d*/)) {
      return 'number';
    }

    // Boolean-like values
    if (stream.match(/^(true|false|yes|no|on|off)/i)) {
      return 'bool';
    }

    // Skip any other character
    stream.next();
    return 'string';
  },
});

// Custom .env highlighting
const envHighlighting = HighlightStyle.define([
  { tag: tags.propertyName, color: '#22d3ee', fontWeight: '500' },
  { tag: tags.operator, color: '#94a3b8' },
  { tag: tags.string, color: '#98c379' },
  { tag: tags.variableName, color: '#c678dd' },
  { tag: tags.number, color: '#d19a66' },
  { tag: tags.bool, color: '#d19a66' },
  { tag: tags.comment, color: '#5c6370', fontStyle: 'italic' },
]);

export type EditorLanguage = 'yaml' | 'env';

interface CodeEditorProps {
  value: string;
  onChange?: (value: string) => void;
  onBlur?: () => void;
  language: EditorLanguage;
  height?: string;
  readOnly?: boolean;
  placeholder?: string;
  showLineNumbers?: boolean;
  className?: string;
}

export function CodeEditor({
  value,
  onChange,
  onBlur,
  language,
  height = '400px',
  readOnly = false,
  placeholder,
  showLineNumbers = true,
  className = '',
}: CodeEditorProps) {
  const extensions = useMemo(() => {
    const baseExtensions = [
      customTheme,
      EditorView.lineWrapping,
    ];

    if (language === 'yaml') {
      baseExtensions.push(
        yaml(),
        syntaxHighlighting(customHighlighting)
      );
    } else if (language === 'env') {
      baseExtensions.push(
        envLanguage,
        syntaxHighlighting(envHighlighting)
      );
    }

    if (onBlur) {
      baseExtensions.push(
        EditorView.domEventHandlers({
          blur: () => {
            onBlur();
            return false;
          },
        })
      );
    }

    return baseExtensions;
  }, [language, onBlur]);

  return (
    <div className={`code-editor-wrapper ${className}`}>
      <CodeMirror
        value={value}
        height={height}
        theme={oneDark}
        extensions={extensions}
        onChange={onChange}
        readOnly={readOnly}
        placeholder={placeholder}
        basicSetup={{
          lineNumbers: showLineNumbers,
          highlightActiveLineGutter: true,
          highlightActiveLine: true,
          foldGutter: true,
          dropCursor: true,
          allowMultipleSelections: true,
          indentOnInput: true,
          bracketMatching: true,
          closeBrackets: true,
          autocompletion: false,
          rectangularSelection: true,
          crosshairCursor: false,
          highlightSelectionMatches: true,
          searchKeymap: true,
        }}
      />
    </div>
  );
}

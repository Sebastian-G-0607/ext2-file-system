import { useState, useRef, useEffect, useCallback } from 'react';
import * as monaco from 'monaco-editor';
import './App.css';

// Configuración de workers para Monaco Editor en Vite
import editorWorker from 'monaco-editor/esm/vs/editor/editor.worker?worker';
import jsonWorker from 'monaco-editor/esm/vs/language/json/json.worker?worker';
import cssWorker from 'monaco-editor/esm/vs/language/css/css.worker?worker';
import htmlWorker from 'monaco-editor/esm/vs/language/html/html.worker?worker';
import tsWorker from 'monaco-editor/esm/vs/language/typescript/ts.worker?worker';

self.MonacoEnvironment = {
  getWorker(_, label) {
    if (label === 'json') {
      return new jsonWorker();
    }
    if (label === 'css' || label === 'scss' || label === 'less') {
      return new cssWorker();
    }
    if (label === 'html' || label === 'handlebars' || label === 'razor') {
      return new htmlWorker();
    }
    if (label === 'typescript' || label === 'javascript') {
      return new tsWorker();
    }
    return new editorWorker();
  },
};

function App() {
  const editorRef = useRef(null);
  const monacoInstance = useRef(null);
  const leftPanelRef = useRef(null);
  const [output, setOutput] = useState('>>\n');
  const [terminalHeight, setTerminalHeight] = useState(35);
  const [isResizing, setIsResizing] = useState(false);

  const startResizing = useCallback(() => {
    setIsResizing(true);
  }, []);

  const stopResizing = useCallback(() => {
    setIsResizing(false);
  }, []);

  const resize = useCallback(
    (mouseMoveEvent) => {
      if (isResizing && leftPanelRef.current) {
        const panelRect = leftPanelRef.current.getBoundingClientRect();
        const newHeight =
          ((panelRect.bottom - mouseMoveEvent.clientY) / panelRect.height) * 100;
        if (newHeight > 10 && newHeight < 85) {
          setTerminalHeight(newHeight);
        }
      }
    },
    [isResizing]
  );

  useEffect(() => {
    window.addEventListener('mousemove', resize);
    window.addEventListener('mouseup', stopResizing);
    return () => {
      window.removeEventListener('mousemove', resize);
      window.removeEventListener('mouseup', stopResizing);
    };
  }, [resize, stopResizing]);

  useEffect(() => {
    if (editorRef.current) {
      monaco.editor.defineTheme('custom-dark', {
        base: 'vs-dark',
        inherit: true,
        rules: [],
        colors: {
          'editor.background': '#27273aff',
        },
      });

      monacoInstance.current = monaco.editor.create(editorRef.current, {
        value: '',
        language: 'shell',
        theme: 'custom-dark',
        automaticLayout: true,
        minimap: { enabled: false },
        fontSize: 14,
        fontFamily: "'JetBrains Mono', 'Fira Code', 'Consolas', monospace",
        fontWeight: 'bold',
        fontLigatures: true,
      });
    }

    return () => {
      monacoInstance.current?.dispose();
    };
  }, []);

  const handleLoadFile = (event) => {
    const file = event.target.files[0];
    if (file) {
      const reader = new FileReader();
      reader.onload = (e) => {
        const content = e.target.result;
        monacoInstance.current?.setValue(content);
      };
      reader.readAsText(file);
    }
    // Reset input value to allow loading the same file again
    event.target.value = '';
  };

  const handleExecute = async () => {
    const code = monacoInstance.current?.getValue();
    if (!code) return;

    setOutput((prev) => prev + '\n>> Executing commands...\n');
    
    try {
      const response = await fetch('http://localhost:8080/parseCommand', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ command: code }),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data = await response.json();
      
      if (data.results && Array.isArray(data.results)) {
        data.results.forEach((res) => {
           setOutput((prev) => prev + res + '\n');
        });
      } else {
         setOutput((prev) => prev + JSON.stringify(data, null, 2) + '\n');
      }

    } catch (error) {
      setOutput((prev) => prev + `Error: ${error.message}\n`);
    }
  };

  const handleClear = () => {
    setOutput('');
  };

  const handleClearEditor = () => {
    monacoInstance.current?.setValue('');
  };

  const colorizeOutput = (text) => {
    // Escapar HTML para evitar inyección
    const escaped = text
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;');
    
    // Aplicar colores con expresiones regulares
    return escaped
      // Patrón: nombreComando -> texto
      .replace(/^(\w+)\s*-&gt;\s*(.*)$/gm, '<span style="color: #cba6f7; font-weight: bold;">$1</span> <span style="color: #89b4fa;">-&gt;</span> <span style="color: #a6e3a1;">$2</span>')
      // Errores (líneas que contienen "error" o "Error")
      .replace(/(.*[Ee]rror.*)/g, '<span style="color: #f38ba8;">$1</span>')
      // Éxito (líneas que contienen "success" o "successfully")
      .replace(/(.*[Ss]uccessfully.*)/g, '<span style="color: #a6e3a1;">$1</span>')
      // Prompt >>
      .replace(/^(&gt;&gt;.*)/gm, '<span style="color: #6c7086;">$1</span>');
  };

  return (
    <div className="app-container">
      <div className="toolbar">
        <div className="toolbar-left">
          <input
            type="file"
            accept=".smia"
            id="file-upload"
            style={{ display: 'none' }}
            onChange={handleLoadFile}
          />
          <label htmlFor="file-upload" className="btn">
            Load Script
          </label>
          <button className="btn execute-btn" onClick={handleExecute}>Execute</button>
          <button className="btn clear-editor-btn" onClick={handleClearEditor}>Clear Editor</button>
          <button className="btn clear-btn" onClick={handleClear}>Clear terminal</button>
        </div>
        <div className="toolbar-title">
          <span className="app-title">ExtreamFS</span>
          <span className="app-subtitle">EXT2 File System</span>
        </div>
      </div>
      
      <div className="main-content">
        <div className="left-panel" ref={leftPanelRef}>
          <div className="editor-wrapper">
            <div className="editor-container" ref={editorRef}></div>
          </div>
          
          <div className="resizer" onMouseDown={startResizing}></div>

          <div className="terminal-wrapper" style={{ height: `${terminalHeight}%`, minHeight: '100px' }}>
            <div className="terminal-header">     Terminal Output</div>
            <div className="terminal-content">
              <pre dangerouslySetInnerHTML={{ __html: colorizeOutput(output) }}></pre>
            </div>
          </div>
        </div>

        <div className="right-sidebar">
          {/* Files */}
          <div className="sidebar-icon" title="Files">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M13 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"></path>
              <polyline points="13 2 13 9 20 9"></polyline>
            </svg>
          </div>
          {/* Search */}
          <div className="sidebar-icon" title="Search">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <circle cx="11" cy="11" r="8"></circle>
              <line x1="21" y1="21" x2="16.65" y2="16.65"></line>
            </svg>
          </div>
          {/* Git Branch */}
          <div className="sidebar-icon" title="Source Control">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <line x1="6" y1="3" x2="6" y2="15"></line>
              <circle cx="18" cy="6" r="3"></circle>
              <circle cx="6" cy="18" r="3"></circle>
              <path d="M18 9a9 9 0 0 1-9 9"></path>
            </svg>
          </div>
          {/* Debug */}
          <div className="sidebar-icon" title="Run and Debug">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <polygon points="5 3 19 12 5 21 5 3"></polygon>
            </svg>
          </div>
          {/* Extensions */}
          <div className="sidebar-icon" title="Extensions">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <rect x="3" y="3" width="7" height="7"></rect>
              <rect x="14" y="3" width="7" height="7"></rect>
              <rect x="14" y="14" width="7" height="7"></rect>
              <rect x="3" y="14" width="7" height="7"></rect>
            </svg>
          </div>

          <div className="sidebar-spacer"></div>

          {/* Account */}
          <div className="sidebar-icon" title="Account">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"></path>
              <circle cx="12" cy="7" r="4"></circle>
            </svg>
          </div>
          {/* Settings */}
          <div className="sidebar-icon" title="Settings">
            <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
              <circle cx="12" cy="12" r="3"></circle>
              <path d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"></path>
            </svg>
          </div>
        </div>
      </div>
    </div>
  );
}

export default App;

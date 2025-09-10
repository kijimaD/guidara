import React, { useState, useCallback } from 'react';
import { BrowserRouter as Router, Routes, Route, Link } from 'react-router-dom';
import ChatInterface from './components/ChatInterface';
import SessionManager from './components/SessionManager';
import { SessionProvider } from './contexts/SessionContext';
import { ApiProvider } from './contexts/ApiContext';
import './App.css';

const App: React.FC = () => {
  const [currentSessionId, setCurrentSessionId] = useState<string | undefined>();

  const handleSessionChange = useCallback((sessionId: string | undefined) => {
    setCurrentSessionId(sessionId);
  }, []);

  return (
    <ApiProvider>
      <SessionProvider>
        <Router>
          <div className="app">
            <header className="app-header">
              <div className="header-content">
                <h1>
                  <Link to="/" className="app-title">
                    Guidara
                  </Link>
                </h1>
                <p className="app-subtitle">Claude Code API Gateway</p>
              </div>
              <nav className="nav">
                <Link to="/" className="nav-link">
                  Chat
                </Link>
                <Link to="/sessions" className="nav-link">
                  Sessions
                </Link>
              </nav>
            </header>

            <main className="app-main">
              <Routes>
                <Route 
                  path="/" 
                  element={
                    <ChatInterface 
                      sessionId={currentSessionId}
                      onSessionChange={handleSessionChange}
                    />
                  } 
                />
                <Route 
                  path="/sessions" 
                  element={
                    <SessionManager 
                      onSessionSelect={handleSessionChange}
                      currentSessionId={currentSessionId}
                    />
                  } 
                />
              </Routes>
            </main>

            <footer className="app-footer">
              <p>
                Powered by{' '}
                <a 
                  href="https://claude.ai/code" 
                  target="_blank" 
                  rel="noopener noreferrer"
                  className="footer-link"
                >
                  Claude Code
                </a>
              </p>
            </footer>
          </div>
        </Router>
      </SessionProvider>
    </ApiProvider>
  );
};

export default App;
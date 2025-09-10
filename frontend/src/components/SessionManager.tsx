import React, { useState } from 'react';
import { useSession } from '../contexts/SessionContext';
import './SessionManager.css';

interface SessionManagerProps {
  onSessionSelect: (sessionId: string) => void;
  currentSessionId?: string;
}

const SessionManager: React.FC<SessionManagerProps> = ({
  onSessionSelect,
  currentSessionId,
}) => {
  const { sessions, deleteSession } = useSession();
  const [filter, setFilter] = useState('');
  const [sortBy, setSortBy] = useState<'lastActivity' | 'createdAt' | 'totalCost'>('lastActivity');

  const formatDate = (date: Date): string => {
    return date.toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
    });
  };

  const formatCost = (usd: number): string => {
    if (usd === 0) return '$0.00';
    if (usd < 0.01) return `$${usd.toFixed(4)}`;
    return `$${usd.toFixed(3)}`;
  };

  const filteredAndSortedSessions = sessions
    .filter(session => {
      if (!filter.trim()) return true;
      const searchTerm = filter.toLowerCase();
      return (
        (session.projectName?.toLowerCase().includes(searchTerm)) ||
        session.workingDir.toLowerCase().includes(searchTerm) ||
        session.id.toLowerCase().includes(searchTerm)
      );
    })
    .sort((a, b) => {
      switch (sortBy) {
        case 'lastActivity':
          return new Date(b.lastActivity).getTime() - new Date(a.lastActivity).getTime();
        case 'createdAt':
          return new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime();
        case 'totalCost':
          return b.totalCost - a.totalCost;
        default:
          return 0;
      }
    });

  const totalSessions = sessions.length;
  const totalCost = sessions.reduce((sum, session) => sum + session.totalCost, 0);
  const totalTurns = sessions.reduce((sum, session) => sum + session.totalTurns, 0);

  const handleDeleteSession = (sessionId: string, event: React.MouseEvent) => {
    event.stopPropagation();
    if (window.confirm('Are you sure you want to delete this session? This action cannot be undone.')) {
      deleteSession(sessionId);
    }
  };

  return (
    <div className="session-manager">
      <div className="session-manager-header">
        <h2>Session Manager</h2>
        <div className="session-stats">
          <div className="stat">
            <span className="stat-label">Sessions:</span>
            <span className="stat-value">{totalSessions}</span>
          </div>
          <div className="stat">
            <span className="stat-label">Total Turns:</span>
            <span className="stat-value">{totalTurns}</span>
          </div>
          <div className="stat">
            <span className="stat-label">Total Cost:</span>
            <span className="stat-value">{formatCost(totalCost)}</span>
          </div>
        </div>
      </div>

      <div className="session-controls">
        <div className="search-bar">
          <input
            type="text"
            placeholder="Search sessions..."
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            className="search-input"
          />
        </div>
        
        <div className="sort-controls">
          <label>Sort by:</label>
          <select
            value={sortBy}
            onChange={(e) => setSortBy(e.target.value as any)}
            className="sort-select"
          >
            <option value="lastActivity">Last Activity</option>
            <option value="createdAt">Created</option>
            <option value="totalCost">Cost</option>
          </select>
        </div>
      </div>

      <div className="session-list">
        {filteredAndSortedSessions.length === 0 ? (
          <div className="no-sessions">
            {filter.trim() ? (
              <p>No sessions match your search criteria.</p>
            ) : (
              <div className="empty-state">
                <h3>No Sessions Yet</h3>
                <p>Start a new conversation to create your first session.</p>
              </div>
            )}
          </div>
        ) : (
          filteredAndSortedSessions.map(session => (
            <div
              key={session.id}
              className={`session-card ${currentSessionId === session.id ? 'active' : ''}`}
              onClick={() => onSessionSelect(session.id)}
            >
              <div className="session-card-header">
                <div className="session-title">
                  <h3>{session.projectName || 'Untitled Session'}</h3>
                  <span className="session-id">#{session.id.split('-')[0]}</span>
                </div>
                <button
                  className="delete-button"
                  onClick={(e) => handleDeleteSession(session.id, e)}
                  title="Delete session"
                >
                  🗑️
                </button>
              </div>
              
              <div className="session-card-content">
                <div className="session-working-dir">
                  <span className="working-dir-label">📁</span>
                  <span className="working-dir-path">{session.workingDir}</span>
                </div>
                
                <div className="session-metadata">
                  <div className="metadata-row">
                    <span>Created: {formatDate(session.createdAt)}</span>
                    <span>Last active: {formatDate(session.lastActivity)}</span>
                  </div>
                  <div className="metadata-row">
                    <span>{session.totalTurns} turns</span>
                    <span>{formatCost(session.totalCost)}</span>
                  </div>
                </div>

                {session.conversationHistory.length > 0 && (
                  <div className="session-preview">
                    <div className="last-message">
                      <strong>Last:</strong> {
                        session.conversationHistory[session.conversationHistory.length - 1]
                          .prompt.substring(0, 80)
                      }{session.conversationHistory[session.conversationHistory.length - 1].prompt.length > 80 ? '...' : ''}
                    </div>
                  </div>
                )}
              </div>
              
              {currentSessionId === session.id && (
                <div className="session-active-indicator">
                  <span>• Active Session</span>
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  );
};

export default SessionManager;
import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import { ChakraProvider } from '@chakra-ui/react';
import SessionInfo from './SessionInfo';
import type { Session } from '../types/api';
import { vi } from 'vitest';

// Mock the session utilities
vi.mock('../utils/sessionUtils', () => ({
  getSessionDisplayTitle: (title?: string, workingDir?: string) => {
    if (title && title.trim() !== '') {
      return title.trim();
    }
    if (!workingDir || workingDir.trim() === '') {
      return 'Untitled Session';
    }
    const cleanPath = workingDir.replace(/\/+$/, '');
    if (cleanPath === '' || cleanPath === '/') {
      return 'Root';
    }
    const pathParts = cleanPath.split('/');
    const lastPart = pathParts[pathParts.length - 1];
    return lastPart || 'Untitled Session';
  }
}));

// Mock session data
const mockSession: Session = {
  id: 'test-session-123',
  title: 'Test Session',
  workingDir: '/home/user/project',
  conversationHistory: [],
  createdAt: new Date('2023-01-01T00:00:00Z'),
  lastActivity: new Date('2023-01-01T01:00:00Z'),
  totalTurns: 3,
  allowDangerous: false
};

const defaultProps = {
  session: mockSession,
  workingDir: '/home/user/project',
  onWorkingDirChange: vi.fn(),
  onTitleChange: vi.fn()
};

const renderWithChakra = (component: React.ReactElement) => {
  return render(
    <ChakraProvider>
      {component}
    </ChakraProvider>
  );
};

describe('SessionInfo Title Editing', () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  test('displays current session title in editable input', () => {
    renderWithChakra(<SessionInfo {...defaultProps} />);
    
    const input = screen.getByDisplayValue('Test Session') as HTMLInputElement;
    expect(input).toBeInTheDocument();
    expect(input.value).toBe('Test Session');
  });

  test('calls onTitleChange when input value changes', async () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <SessionInfo {...defaultProps} onTitleChange={mockOnTitleChange} />
    );
    
    const input = screen.getByPlaceholderText('Enter session title');
    
    // Type new title
    fireEvent.change(input, { target: { value: 'New Session Title' } });
    
    expect(mockOnTitleChange).toHaveBeenCalledWith('test-session-123', 'New Session Title');
  });



  test('handles empty title input gracefully', () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <SessionInfo {...defaultProps} onTitleChange={mockOnTitleChange} />
    );
    
    const input = screen.getByPlaceholderText('Enter session title');
    
    // Clear input completely
    fireEvent.change(input, { target: { value: '' } });
    
    expect(mockOnTitleChange).toHaveBeenCalledWith('test-session-123', '');
  });

  test('handles whitespace-only title input', () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <SessionInfo {...defaultProps} onTitleChange={mockOnTitleChange} />
    );
    
    const input = screen.getByPlaceholderText('Enter session title');
    
    // Enter only whitespace
    fireEvent.change(input, { target: { value: '   ' } });
    
    expect(mockOnTitleChange).toHaveBeenCalledWith('test-session-123', '   ');
  });

  test('does not call onTitleChange when session is null', () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <SessionInfo {...defaultProps} session={undefined} onTitleChange={mockOnTitleChange} />
    );
    
    // Should show "No Active Session" instead of title editing UI
    expect(screen.getByText('No Active Session')).toBeInTheDocument();
    expect(screen.queryByPlaceholderText('Enter session title')).not.toBeInTheDocument();
  });

  test('does not call onTitleChange when onTitleChange prop is undefined', () => {
    // This test just ensures the component doesn't crash when onTitleChange is undefined
    renderWithChakra(
      <SessionInfo {...defaultProps} onTitleChange={undefined} />
    );
    
    const input = screen.getByPlaceholderText('Enter session title');
    
    // This should not crash the component
    fireEvent.change(input, { target: { value: 'Some Title' } });
    
    // Just ensure the input works without errors
    expect(input).toBeInTheDocument();
  });

  test('displays session metadata correctly', () => {
    renderWithChakra(<SessionInfo {...defaultProps} />);
    
    expect(screen.getByText('3t')).toBeInTheDocument(); // totalTurns with 't' suffix
    expect(screen.getByText('project')).toBeInTheDocument(); // workingDir directory name
  });

  test('displays default title when session title is empty', () => {
    const sessionWithoutTitle: Session = {
      ...mockSession,
      title: undefined
    };
    
    renderWithChakra(
      <SessionInfo {...defaultProps} session={sessionWithoutTitle} />
    );
    
    // Should display the last directory name from workingDir
    expect(screen.getByText('project')).toBeInTheDocument();
  });


  test('Settings button toggles settings panel', () => {
    renderWithChakra(<SessionInfo {...defaultProps} />);
    
    const settingsButton = screen.getByRole('button');
    
    // Settings panel should not be visible initially
    expect(screen.queryByText('Directory')).not.toBeInTheDocument();
    
    // Click to show settings
    fireEvent.click(settingsButton);
    expect(screen.getByText('Directory')).toBeInTheDocument();
    
    // Click again to hide settings
    fireEvent.click(settingsButton);
    expect(screen.queryByText('Directory')).not.toBeInTheDocument();
  });
});
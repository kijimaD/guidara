import React from "react";
import { render, screen, fireEvent } from "@testing-library/react";
import { ChakraProvider } from "@chakra-ui/react";
import TalkInfo from "./TalkInfo";
import type { Talk } from "../types/api";
import { vi } from "vitest";

// Mock the talk utilities
vi.mock("../utils/talkUtils", () => ({
  getTalkDisplayTitle: (title?: string, workingDir?: string) => {
    if (title && title.trim() !== "") {
      return title.trim();
    }
    if (!workingDir || workingDir.trim() === "") {
      return "Untitled Talk";
    }
    const cleanPath = workingDir.replace(/\/+$/, "");
    if (cleanPath === "" || cleanPath === "/") {
      return "Root";
    }
    const pathParts = cleanPath.split("/");
    const lastPart = pathParts[pathParts.length - 1];
    return lastPart || "Untitled Talk";
  },
}));

// Mock talk data
const mockTalk: Talk = {
  id: "test-talk-123",
  title: "Test Talk",
  workingDir: "/home/user/project",
  conversationHistory: [],
  createdAt: new Date("2023-01-01T00:00:00Z"),
  lastActivity: new Date("2023-01-01T01:00:00Z"),
  totalTurns: 3,
  allowDangerous: false,
};

const defaultProps = {
  talk: mockTalk,
  workingDir: "/home/user/project",
  onWorkingDirChange: vi.fn(),
  onTitleChange: vi.fn(),
};

const renderWithChakra = (component: React.ReactElement) => {
  return render(<ChakraProvider>{component}</ChakraProvider>);
};

describe("TalkInfo Title Editing", () => {
  beforeEach(() => {
    vi.clearAllMocks();
  });

  test("displays current talk title in editable input", () => {
    renderWithChakra(<TalkInfo {...defaultProps} />);

    const input = screen.getByDisplayValue("Test Talk") as HTMLInputElement;
    expect(input).toBeInTheDocument();
    expect(input.value).toBe("Test Talk");
  });

  test("calls onTitleChange when input value changes", async () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <TalkInfo {...defaultProps} onTitleChange={mockOnTitleChange} />,
    );

    const input = screen.getByPlaceholderText("Enter talk title");

    // Type new title
    fireEvent.change(input, { target: { value: "New Talk Title" } });

    expect(mockOnTitleChange).toHaveBeenCalledWith(
      "test-talk-123",
      "New Talk Title",
    );
  });

  test("handles empty title input gracefully", () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <TalkInfo {...defaultProps} onTitleChange={mockOnTitleChange} />,
    );

    const input = screen.getByPlaceholderText("Enter talk title");

    // Clear input completely
    fireEvent.change(input, { target: { value: "" } });

    expect(mockOnTitleChange).toHaveBeenCalledWith("test-talk-123", "");
  });

  test("handles whitespace-only title input", () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <TalkInfo {...defaultProps} onTitleChange={mockOnTitleChange} />,
    );

    const input = screen.getByPlaceholderText("Enter talk title");

    // Enter only whitespace
    fireEvent.change(input, { target: { value: "   " } });

    expect(mockOnTitleChange).toHaveBeenCalledWith("test-talk-123", "   ");
  });

  test("does not call onTitleChange when talk is null", () => {
    const mockOnTitleChange = vi.fn();
    renderWithChakra(
      <TalkInfo
        {...defaultProps}
        talk={undefined}
        onTitleChange={mockOnTitleChange}
      />,
    );

    // Should show "No Active Talk" instead of title editing UI
    expect(screen.getByText("No Active Talk")).toBeInTheDocument();
    expect(
      screen.queryByPlaceholderText("Enter talk title"),
    ).not.toBeInTheDocument();
  });

  test("does not call onTitleChange when onTitleChange prop is undefined", () => {
    // This test just ensures the component doesn't crash when onTitleChange is undefined
    renderWithChakra(
      <TalkInfo {...defaultProps} onTitleChange={undefined} />,
    );

    const input = screen.getByPlaceholderText("Enter talk title");

    // This should not crash the component
    fireEvent.change(input, { target: { value: "Some Title" } });

    // Just ensure the input works without errors
    expect(input).toBeInTheDocument();
  });

  test("displays talk metadata correctly", () => {
    renderWithChakra(<TalkInfo {...defaultProps} />);

    expect(screen.getByText("3t")).toBeInTheDocument(); // totalTurns with 't' suffix
    expect(screen.getByText("project")).toBeInTheDocument(); // workingDir directory name
  });

  test("displays default title when talk title is empty", () => {
    const talkWithoutTitle: Talk = {
      ...mockTalk,
      title: undefined,
    };

    renderWithChakra(
      <TalkInfo {...defaultProps} talk={talkWithoutTitle} />,
    );

    // Should display the last directory name from workingDir
    expect(screen.getByText("project")).toBeInTheDocument();
  });

  test("Settings button toggles settings panel", () => {
    renderWithChakra(<TalkInfo {...defaultProps} />);

    const settingsButton = screen.getByRole("button");

    // Settings panel should not be visible initially
    expect(screen.queryByText("Directory")).not.toBeInTheDocument();

    // Click to show settings
    fireEvent.click(settingsButton);
    expect(screen.getByText("Directory")).toBeInTheDocument();

    // Click again to hide settings
    fireEvent.click(settingsButton);
    expect(screen.queryByText("Directory")).not.toBeInTheDocument();
  });
});
/**
 * Extract the last directory name from a path to use as default title
 * @param workingDir - The working directory path
 * @returns The last directory name or "Untitled Talk" as fallback
 */
export const getDefaultTitleFromPath = (workingDir: string): string => {
  if (!workingDir || workingDir.trim() === "") {
    return "Untitled Talk";
  }

  // Remove trailing slashes
  const cleanPath = workingDir.replace(/\/+$/, "");

  // Handle root directory
  if (cleanPath === "" || cleanPath === "/") {
    return "Root";
  }

  // Extract the last part of the path
  const pathParts = cleanPath.split("/");
  const lastPart = pathParts[pathParts.length - 1];

  return lastPart || "Untitled Talk";
};

/**
 * Get the display title for a talk
 * @param title - The talk title (optional)
 * @param workingDir - The working directory path
 * @returns The title to display
 */
export const getTalkDisplayTitle = (
  title?: string,
  workingDir?: string,
): string => {
  if (title && title.trim() !== "") {
    return title.trim();
  }

  return getDefaultTitleFromPath(workingDir || "");
};
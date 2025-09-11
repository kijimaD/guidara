import React, { useState, useEffect } from "react";
import {
  Box,
  VStack,
  Text,
  Button,
  Icon,
  Spinner,
  Alert,
  AlertIcon,
  HStack,
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
} from "@chakra-ui/react";
import { FiFolder, FiChevronRight } from "react-icons/fi";
import { useApi } from "../contexts/ApiContext";
import type { DirectoryEntry } from "../types/api";

interface DirectorySelectorProps {
  selectedPath: string;
  onPathChange: (path: string) => void;
}

const DirectorySelector: React.FC<DirectorySelectorProps> = ({
  selectedPath,
  onPathChange,
}) => {
  const { getDirectories } = useApi();
  const [directories, setDirectories] = useState<DirectoryEntry[]>([]);
  const [baseDirectory, setBaseDirectory] = useState<string>("");
  const [currentPath, setCurrentPath] = useState<string>("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Load base directories on mount
  useEffect(() => {
    loadDirectories();
  }, []);

  const loadDirectories = async (path?: string) => {
    setLoading(true);
    setError(null);

    try {
      const response = await getDirectories(path);

      if (response.error) {
        setError(response.error);
      } else {
        setDirectories(response.directories);
        setBaseDirectory(response.baseDirectory);
        setCurrentPath(response.currentPath);
      }
    } catch (err: any) {
      setError(err.message || "Failed to load directories");
    } finally {
      setLoading(false);
    }
  };

  const handleDirectoryClick = (directory: DirectoryEntry) => {
    if (directory.isDir) {
      loadDirectories(directory.path);
    }
  };

  const handleSelectPath = (path: string) => {
    onPathChange(path);
  };

  const getBreadcrumbParts = (path: string, basePath: string) => {
    if (!path || !basePath) return [];

    // Get relative path from base directory
    const relativePath = path.startsWith(basePath)
      ? path.substring(basePath.length).replace(/^\//, "")
      : path;

    if (!relativePath) return [];

    const parts = relativePath.split("/").filter(Boolean);
    const breadcrumbs = [];
    let currentPath = basePath;

    for (let i = 0; i < parts.length; i++) {
      currentPath += "/" + parts[i];
      breadcrumbs.push({
        name: parts[i],
        path: currentPath,
      });
    }

    return breadcrumbs;
  };

  // Removed unused function goToParentDirectory

  return (
    <Box>
      <VStack align="stretch" spacing={4}>
        {/* Breadcrumb Navigation */}
        {currentPath && (
          <Box>
            <HStack spacing={2} mb={2}>
              <Button size="xs" onClick={() => loadDirectories()}>
                Home
              </Button>
              <Icon as={FiChevronRight} color="gray.400" boxSize={3} />
            </HStack>

            <Breadcrumb
              separator={<Icon as={FiChevronRight} color="gray.400" />}
            >
              {getBreadcrumbParts(currentPath, baseDirectory).map(
                (breadcrumb) => (
                  <BreadcrumbItem key={breadcrumb.path}>
                    <BreadcrumbLink
                      fontSize="sm"
                      onClick={() => loadDirectories(breadcrumb.path)}
                      color="blue.500"
                      cursor="pointer"
                    >
                      {breadcrumb.name}
                    </BreadcrumbLink>
                  </BreadcrumbItem>
                ),
              )}
            </Breadcrumb>
          </Box>
        )}

        {/* Current Path Selection */}
        {currentPath && (
          <Box
            p={3}
            bg="blue.50"
            border="1px"
            borderColor="blue.200"
            borderRadius="md"
          >
            <HStack justify="space-between">
              <VStack align="start" spacing={1}>
                <Text fontSize="sm" fontWeight="medium" color="blue.800">
                  Current Directory:
                </Text>
                <Text fontSize="sm" fontFamily="mono" color="blue.700">
                  {currentPath}
                </Text>
              </VStack>
              <Button
                size="sm"
                colorScheme="blue"
                onClick={() => handleSelectPath(currentPath)}
                isDisabled={selectedPath === currentPath}
              >
                {selectedPath === currentPath ? "Selected" : "Select"}
              </Button>
            </HStack>
          </Box>
        )}

        {/* Error Display */}
        {error && (
          <Alert status="error">
            <AlertIcon />
            {error}
          </Alert>
        )}

        {/* Directory List */}
        <Box>
          {loading ? (
            <Box textAlign="center" p={4}>
              <Spinner size="md" />
              <Text mt={2} fontSize="sm" color="gray.600">
                Loading directories...
              </Text>
            </Box>
          ) : (
            <VStack align="stretch" spacing={1}>
              {directories.length === 0 ? (
                <Text fontSize="sm" color="gray.500" textAlign="center" p={4}>
                  No directories found
                </Text>
              ) : (
                directories.map((directory) => (
                  <Box
                    key={directory.path}
                    p={2}
                    bg="white"
                    border="1px"
                    borderColor="gray.200"
                    borderRadius="md"
                    cursor="pointer"
                    _hover={{ bg: "gray.50", borderColor: "gray.300" }}
                    onClick={() => handleDirectoryClick(directory)}
                  >
                    <HStack>
                      <Icon as={FiFolder} color="blue.500" />
                      <Text fontSize="sm" flex="1">
                        {directory.name}
                      </Text>
                      <Icon as={FiChevronRight} color="gray.400" boxSize={3} />
                    </HStack>
                  </Box>
                ))
              )}
            </VStack>
          )}
        </Box>

        {/* Selected Path Display */}
        {selectedPath && (
          <Box
            p={3}
            bg="green.50"
            border="1px"
            borderColor="green.200"
            borderRadius="md"
          >
            <Text fontSize="sm" fontWeight="medium" color="green.800" mb={1}>
              Selected Directory:
            </Text>
            <Text fontSize="sm" fontFamily="mono" color="green.700">
              {selectedPath}
            </Text>
          </Box>
        )}
      </VStack>
    </Box>
  );
};

export default DirectorySelector;

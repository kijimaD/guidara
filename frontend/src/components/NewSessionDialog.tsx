import React, { useState } from "react";
import {
  Modal,
  ModalOverlay,
  ModalContent,
  ModalHeader,
  ModalFooter,
  ModalBody,
  ModalCloseButton,
  Button,
  Input,
  FormControl,
  FormLabel,
  VStack,
  HStack,
  Box,
  Text,
} from "@chakra-ui/react";
import DirectorySelector from "./DirectorySelector";

interface NewSessionDialogProps {
  isOpen: boolean;
  onClose: () => void;
  onCreate: (projectName: string, workingDir: string) => void;
}

const NewSessionDialog: React.FC<NewSessionDialogProps> = ({
  isOpen,
  onClose,
  onCreate,
}) => {
  const [projectName, setProjectName] = useState("");
  const [workingDir, setWorkingDir] = useState("");
  const [showDirectorySelector, setShowDirectorySelector] = useState(false);

  const handleCreate = () => {
    // Use project name or a default based on directory
    const finalProjectName =
      projectName.trim() || workingDir.split("/").pop() || "New Session";
    const finalWorkingDir = workingDir.trim() || "/tmp";

    onCreate(finalProjectName, finalWorkingDir);

    // Reset form
    setProjectName("");
    setWorkingDir("");
    setShowDirectorySelector(false);
    onClose();
  };

  const handleCancel = () => {
    // Reset form
    setProjectName("");
    setWorkingDir("");
    setShowDirectorySelector(false);
    onClose();
  };

  return (
    <Modal isOpen={isOpen} onClose={handleCancel} size="lg">
      <ModalOverlay />
      <ModalContent>
        <ModalHeader>New Session</ModalHeader>
        <ModalCloseButton />
        <ModalBody>
          <VStack spacing={4} align="stretch">
            <FormControl>
              <FormLabel fontSize="sm">Project Name</FormLabel>
              <Input
                value={projectName}
                onChange={(e) => setProjectName(e.target.value)}
                placeholder="Enter project name (optional)"
                size="sm"
              />
              <Text fontSize="xs" color="gray.500" mt={1}>
                If empty, will use the directory name as project name
              </Text>
            </FormControl>

            <FormControl>
              <FormLabel fontSize="sm">Working Directory</FormLabel>
              <HStack>
                <Input
                  value={workingDir}
                  onChange={(e) => setWorkingDir(e.target.value)}
                  placeholder="/path/to/project"
                  size="sm"
                  fontFamily="mono"
                  flex="1"
                />
                <Button
                  size="sm"
                  onClick={() =>
                    setShowDirectorySelector(!showDirectorySelector)
                  }
                  variant="outline"
                >
                  Browse
                </Button>
              </HStack>
              <Text fontSize="xs" color="gray.500" mt={1}>
                Directory where Claude Code commands will run
              </Text>
            </FormControl>

            {showDirectorySelector && (
              <Box
                border="1px"
                borderColor="gray.200"
                rounded="md"
                p={3}
                maxH="300px"
                overflowY="auto"
              >
                <DirectorySelector
                  selectedPath={workingDir}
                  onPathChange={(path) => {
                    setWorkingDir(path);
                    setShowDirectorySelector(false);
                  }}
                />
              </Box>
            )}

            <Box
              bg="blue.50"
              p={3}
              rounded="md"
              border="1px"
              borderColor="blue.200"
            >
              <Text fontSize="sm" color="blue.800" mb={2}>
                <strong>About Sessions:</strong>
              </Text>
              <VStack align="start" spacing={1} fontSize="xs" color="blue.700">
                <Text>
                  • Each session has its own project name and working directory
                </Text>
                <Text>
                  • You can change these settings later in the session sidebar
                </Text>
                <Text>
                  • Sessions are saved locally and persist between browser
                  sessions
                </Text>
              </VStack>
            </Box>
          </VStack>
        </ModalBody>
        <ModalFooter>
          <Button variant="ghost" mr={3} onClick={handleCancel}>
            Cancel
          </Button>
          <Button colorScheme="blue" onClick={handleCreate}>
            Create Session
          </Button>
        </ModalFooter>
      </ModalContent>
    </Modal>
  );
};

export default NewSessionDialog;

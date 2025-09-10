import React from 'react';
import { BrowserRouter as Router, Routes, Route, Link } from 'react-router-dom';
import { 
  ChakraProvider, 
  Box, 
  Flex, 
  Heading, 
  Text, 
  Button, 
  Spacer,
  Link as ChakraLink,
  Container
} from '@chakra-ui/react';
import MainLayout from './components/MainLayout';
import SessionManager from './components/SessionManager';
import { SessionProvider } from './contexts/SessionContext';
import { ApiProvider } from './contexts/ApiContext';

const App: React.FC = () => {
  return (
    <ChakraProvider>
      <ApiProvider>
        <SessionProvider>
          <Router>
            <Routes>
              {/* Main chat interface with sidebar */}
              <Route 
                path="/" 
                element={<MainLayout />}
              />
              {/* Legacy sessions page (optional) */}
              <Route 
                path="/sessions" 
                element={
                  <Box minHeight="100vh" bg="gray.50">
                    {/* Header */}
                    <Box bg="white" borderBottom="1px" borderColor="gray.200" shadow="sm">
                      <Container maxW="6xl">
                        <Flex py={4} align="center">
                          <Box>
                            <Heading as="h1" size="lg" color="blue.600">
                              <Link to="/" style={{ textDecoration: 'none' }}>
                                Guidara
                              </Link>
                            </Heading>
                            <Text fontSize="sm" color="gray.600">
                              Claude Code API Gateway
                            </Text>
                          </Box>
                          <Spacer />
                          <Flex gap={4}>
                            <Link to="/">
                              <Button
                                variant="ghost"
                                colorScheme="blue"
                                size="sm"
                              >
                                Chat
                              </Button>
                            </Link>
                            <Link to="/sessions">
                              <Button
                                variant="ghost"
                                colorScheme="blue"
                                size="sm"
                              >
                                Sessions
                              </Button>
                            </Link>
                          </Flex>
                        </Flex>
                      </Container>
                    </Box>

                    {/* Main Content */}
                    <Container maxW="6xl" py={6} flex="1">
                      <SessionManager 
                        onSessionSelect={(sessionId) => {
                          // Navigate to main layout with selected session
                          window.location.href = `/?session=${sessionId}`;
                        }}
                        currentSessionId={undefined}
                      />
                    </Container>

                    {/* Footer */}
                    <Box bg="white" borderTop="1px" borderColor="gray.200" py={4}>
                      <Container maxW="6xl">
                        <Text fontSize="sm" color="gray.600" textAlign="center">
                          Powered by{' '}
                          <ChakraLink 
                            href="https://claude.ai/code" 
                            isExternal 
                            color="blue.500"
                            fontWeight="medium"
                          >
                            Claude Code
                          </ChakraLink>
                        </Text>
                      </Container>
                    </Box>
                  </Box>
                } 
              />
            </Routes>
          </Router>
        </SessionProvider>
      </ApiProvider>
    </ChakraProvider>
  );
};

export default App;
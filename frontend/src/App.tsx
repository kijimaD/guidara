import React from "react";
import { ChakraProvider } from "@chakra-ui/react";
import MainLayout from "./components/MainLayout";
import { SessionProvider } from "./contexts/SessionContext";
import { ApiProvider } from "./contexts/ApiContext";

const App: React.FC = () => {
  return (
    <ChakraProvider>
      <ApiProvider baseURL="http://localhost:8010">
        <SessionProvider>
          <MainLayout />
        </SessionProvider>
      </ApiProvider>
    </ChakraProvider>
  );
};

export default App;

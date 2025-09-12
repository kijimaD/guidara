import React from "react";
import { ChakraProvider } from "@chakra-ui/react";
import MainLayout from "./components/MainLayout";
import { TalkProvider } from "./contexts/TalkContext";
import { ApiProvider } from "./contexts/ApiContext";

const App: React.FC = () => {
  return (
    <ChakraProvider>
      <ApiProvider>
        <TalkProvider>
          <MainLayout />
        </TalkProvider>
      </ApiProvider>
    </ChakraProvider>
  );
};

export default App;

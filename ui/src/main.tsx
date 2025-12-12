import { BrowserRouter, Routes, Route } from "react-router-dom";

import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import { Provider as ReduxProvider } from 'react-redux'
import store from './store/store.ts'
import Nav from './components/Nav/Nav'
import ListPage from './pages/ListPage/ListPage.tsx'
import FormPage from './pages/FormPage/FormPage.tsx'
import { ChakraProvider, defaultSystem } from "@chakra-ui/react";

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <ReduxProvider store={store}>
        <ChakraProvider value={defaultSystem}>
          <Nav>
            <Routes>
              <Route path="/form" element={<FormPage />} />
              <Route path="/" element={<ListPage />} />
            </Routes>
          </Nav>
        </ChakraProvider>
      </ReduxProvider>
    </BrowserRouter>

  </StrictMode>,
)

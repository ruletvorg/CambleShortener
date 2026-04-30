import { BrowserRouter, Routes, Route } from "react-router-dom";
import LinksList from "./pages/LinksList";
import LinkDetail from "./pages/LinkDetail";

export default function App() {
  return (
    <BrowserRouter>
      <div className="app">
        <header>
          <h1>Camble Shortener</h1>
        </header>
        <main>
          <Routes>
            <Route path="/" element={<LinksList />} />
            <Route path="/links/:id" element={<LinkDetail />} />
          </Routes>
        </main>
      </div>
    </BrowserRouter>
  );
}

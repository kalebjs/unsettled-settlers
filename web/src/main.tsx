import "@fontsource-variable/sn-pro/wght.css";
import "./styles.css";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { RouterProvider } from "@tanstack/react-router";
import { createRoot } from "react-dom/client";
import { Toaster } from "sonner";
import { router } from "./router";

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
      refetchOnWindowFocus: false,
    },
  },
});

async function boot() {
  // Load SN Pro before the first render so 3D number tokens and harbor signs
  // can paint crisp SN Pro numerals onto their canvas textures.
  try {
    await document.fonts.load('900 64px "SN Pro Variable"');
    await document.fonts.load('800 32px "SN Pro Variable"');
    await document.fonts.ready;
  } catch {
    // If the Font Loading API is unavailable, fall back to the CSS stack.
  }

  const root = document.getElementById("root");
  if (!root) throw new Error("Root element #root is missing");

  createRoot(root).render(
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
      <Toaster
        position="top-center"
        offset={16}
        gap={8}
        visibleToasts={3}
        toastOptions={{
          style: {
            background: "#10353a",
            color: "#fff8ea",
            border: "1px solid rgba(247, 234, 208, 0.18)",
            borderRadius: "1rem",
            boxShadow: "0 18px 40px -16px rgba(0, 0, 0, 0.65)",
            fontWeight: 700,
            fontFamily: '"SN Pro Variable", ui-sans-serif, system-ui, sans-serif',
          },
        }}
      />
    </QueryClientProvider>,
  );
}

void boot();

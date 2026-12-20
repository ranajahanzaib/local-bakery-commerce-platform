import type { Metadata } from "next";
import "./style.css";
import Theme from "./theme";
export const metadata: Metadata = {
  title: "PorchLoaf — Local bakery marketplace",
  description: "Discover fresh, scheduled bakes from neighborhood bakeries.",
};
export default function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        {children}
        <footer className="themeFooter">
          <Theme />
        </footer>
      </body>
    </html>
  );
}

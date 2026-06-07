import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import "@mantine/core/styles.css";
import "./globals.css";

import { ColorSchemeScript, MantineProvider, createTheme, MantineColorsTuple } from "@mantine/core";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "mono-grpc",
  description: "A high-performance backend, radically simplified.",
};

// Monochromatic Zinc-like palette
const zincPalette: MantineColorsTuple = [
  "#fafafa", // 0
  "#f4f4f5", // 1
  "#e4e4e7", // 2
  "#d4d4d8", // 3
  "#a1a1aa", // 4
  "#71717a", // 5
  "#52525b", // 6
  "#3f3f46", // 7
  "#27272a", // 8
  "#09090b", // 9 (Deepest background)
];

const theme = createTheme({
  primaryColor: "dark",
  fontFamily: "var(--font-geist-sans), sans-serif",
  headings: {
    fontFamily: "var(--font-geist-sans), sans-serif",
  },
  colors: {
    dark: zincPalette,
  },
  components: {
    Paper: {
      defaultProps: {
        radius: "md",
        withBorder: true,
      },
      styles: {
        root: {
          backgroundColor: 'var(--mantine-color-dark-9)',
          borderColor: 'var(--mantine-color-dark-8)',
        }
      }
    },
    Button: {
      defaultProps: {
        radius: "md",
      },
      styles: {
        root: {
          border: 'none',
        }
      }
    }
  }
});

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html
      lang="en"
      className={`${geistSans.variable} ${geistMono.variable}`}
      suppressHydrationWarning
    >
      <head>
        <ColorSchemeScript defaultColorScheme="dark" />
      </head>
      <body style={{ minHeight: "100vh", display: "flex", flexDirection: "column", backgroundColor: 'var(--mantine-color-dark-9)', color: 'var(--mantine-color-dark-0)', margin: 0 }}>
        <MantineProvider defaultColorScheme="dark" theme={theme}>
          {children}
        </MantineProvider>
      </body>
    </html>
  );
}

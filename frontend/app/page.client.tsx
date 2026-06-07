"use client";

import { Box, Flex, Group, Anchor, Text } from "@mantine/core";
import { Blocks } from "lucide-react";
import Link from "next/link";
import HeroSection from "./_components/HeroSection";
import FeatureSection from "./_components/FeatureSection";

export default function LandingPageClient() {
  return (
    <Box style={{ minHeight: "100vh", display: "flex", flexDirection: "column", backgroundColor: "var(--mantine-color-dark-9)", color: "var(--mantine-color-dark-0)" }}>
      <Box px="xl" py="md" style={{ borderBottom: "1px solid var(--mantine-color-dark-8)" }}>
        <Flex align="center" justify="space-between">
          <Group gap="xs" align="center">
            <Blocks size={20} color="var(--mantine-color-dark-0)" />
            <Text fw={600} size="sm" style={{ letterSpacing: "-0.025em" }}>
              gRPC Microservices
            </Text>
          </Group>
          <Group gap="xl">
            <Anchor component={Link} href="/docs" c="dark.4" size="sm" fw={500} underline="never" style={{ transition: "color 0.2s" }} onMouseEnter={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-0)")} onMouseLeave={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-4)")}>
              Documentation
            </Anchor>
            <Anchor component={Link} href="/auth" bg="dark.0" c="dark.9" px="md" py={8} size="sm" fw={500} style={{ borderRadius: "6px", transition: "background-color 0.2s" }} underline="never" onMouseEnter={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-2)")} onMouseLeave={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-0)")}>
              Sign in
            </Anchor>
          </Group>
        </Flex>
      </Box>

      <Box style={{ flex: 1 }}>
        <HeroSection />
        <FeatureSection />
      </Box>

      <Box px="xl" py={48} bg="dark.9" style={{ borderTop: "1px solid var(--mantine-color-dark-8)" }}>
        <Flex direction={{ base: "column", md: "row" }} align="center" justify="space-between" gap="xl">
          <Group gap="xs" c="dark.5">
            <Blocks size={16} />
            <Text size="sm">© {new Date().getFullYear()} gRPC Microservices. All rights reserved.</Text>
          </Group>
          <Group gap="xl">
            <Anchor component={Link} href="/privacy" size="sm" c="dark.5" underline="never" style={{ transition: "color 0.2s" }} onMouseEnter={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-0)")} onMouseLeave={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-5)")}>Privacy</Anchor>
            <Anchor component={Link} href="/terms" size="sm" c="dark.5" underline="never" style={{ transition: "color 0.2s" }} onMouseEnter={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-0)")} onMouseLeave={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-5)")}>Terms</Anchor>
            <Anchor href="https://github.com/misbakhul29" target="_blank" size="sm" c="dark.5" underline="never" style={{ transition: "color 0.2s" }} onMouseEnter={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-0)")} onMouseLeave={(e) => (e.currentTarget.style.color = "var(--mantine-color-dark-5)")}>GitHub</Anchor>
          </Group>
        </Flex>
      </Box>
    </Box>
  );
}

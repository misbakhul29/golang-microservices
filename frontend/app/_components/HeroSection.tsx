"use client";

import { Container, Title, Text, Button, Group, Badge, Center, Box } from "@mantine/core";
import { ArrowRight } from "lucide-react";
import Link from "next/link";
import { motion } from "framer-motion";

export default function HeroSection() {
  return (
    <Container size="md" py={120} style={{ textAlign: "center" }}>
      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, ease: "easeOut" }}
      >
        <Center mb={32}>
          <Badge
            variant="outline"
            color="dark.4"
            radius="xl"
            bg="dark.8"
            style={{ textTransform: "none", borderColor: "var(--mantine-color-dark-8)" }}
          >
            <Group gap={8} align="center">
              <Box w={8} h={8} style={{ borderRadius: "50%", backgroundColor: "var(--mantine-color-dark-0)" }} />
              <Text size="xs" fw={500} c="dark.4">v1.0 is now available</Text>
            </Group>
          </Badge>
        </Center>
      </motion.div>

      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, ease: "easeOut", delay: 0.1 }}
      >
        <Title
          order={1}
          style={{ fontSize: "clamp(2.5rem, 5vw, 3.75rem)", lineHeight: 1.1, fontWeight: 700, letterSpacing: "-0.025em", marginBottom: 24, color: "var(--mantine-color-dark-0)" }}
        >
          A high-performance backend, radically simplified.
        </Title>
      </motion.div>

      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, ease: "easeOut", delay: 0.2 }}
      >
        <Text size="lg" c="dark.4" mb={40} mx="auto" maw={672} style={{ lineHeight: 1.6 }}>
          Deploy microservices effortlessly. Mono-grpc combines the speed of gRPC
          with the accessibility of a REST gateway, securely authenticated by NextAuth.
        </Text>
      </motion.div>

      <motion.div
        initial={{ opacity: 0, y: 10 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, ease: "easeOut", delay: 0.3 }}
      >
        <Group justify="center" gap="md">
          <Button
            component={Link}
            href="/auth"
            size="md"
            rightSection={<ArrowRight size={16} />}
            bg="dark.0"
            c="dark.9"
            style={{ transition: "background-color 0.2s" }}
            onMouseEnter={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-2)")}
            onMouseLeave={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-0)")}
          >
            Get started
          </Button>
          <Button
            component={Link}
            href="/docs"
            size="md"
            variant="default"
            bg="dark.9"
            c="dark.0"
            style={{ borderColor: "var(--mantine-color-dark-8)", transition: "background-color 0.2s" }}
            onMouseEnter={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-8)")}
            onMouseLeave={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-9)")}
          >
            Read the docs
          </Button>
        </Group>
      </motion.div>
    </Container>
  );
}

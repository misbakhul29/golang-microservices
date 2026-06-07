"use client";

import { SimpleGrid, Paper, Title, Text, Container, Center, Box } from "@mantine/core";
import { Zap, Blocks, Shield } from "lucide-react";
import { motion } from "framer-motion";

const features = [
  {
    title: "Blazing Fast",
    description:
      "Powered by Go and gRPC, maximizing throughput and minimizing latency for your internal service calls.",
    icon: Zap,
  },
  {
    title: "REST Gateway",
    description:
      "Automatically transpile gRPC to RESTful JSON endpoints using Envoy or gRPC-Gateway proxy.",
    icon: Blocks,
  },
  {
    title: "Secure by Default",
    description:
      "Built-in JWT session management integrated directly with NextAuth and strictly typed contracts.",
    icon: Shield,
  },
];

export default function FeatureSection() {
  return (
    <Box bg="dark.8" style={{ borderTop: "1px solid var(--mantine-color-dark-8)" }}>
      <Container size="lg" py={96}>
        <SimpleGrid cols={{ base: 1, md: 3 }} spacing="xl">
          {features.map((feature, index) => {
            const Icon = feature.icon;
            return (
              <motion.div
                key={feature.title}
                initial={{ opacity: 0, y: 20 }}
                whileInView={{ opacity: 1, y: 0 }}
                viewport={{ once: true, margin: "-50px" }}
                transition={{ duration: 0.5, delay: index * 0.1 }}
              >
                <Paper p="md" radius="md" bg="transparent" style={{ border: "none", boxShadow: "none" }}>
                  <Center w={40} h={40} mb="md" bg="dark.9" style={{ borderRadius: "6px", border: "1px solid var(--mantine-color-dark-8)" }}>
                    <Icon size={20} color="var(--mantine-color-dark-0)" />
                  </Center>
                  <Title order={3} mb="xs" c="dark.0" fw={600} size="lg">
                    {feature.title}
                  </Title>
                  <Text size="sm" c="dark.4" style={{ lineHeight: 1.6 }}>
                    {feature.description}
                  </Text>
                </Paper>
              </motion.div>
            );
          })}
        </SimpleGrid>
      </Container>
    </Box>
  );
}

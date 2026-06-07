"use client";

import { SimpleGrid, Paper, Group, Text } from "@mantine/core";
import { Activity, Users, Database } from "lucide-react";

export default function StatCards() {
  return (
    <SimpleGrid cols={{ base: 1, sm: 3 }} spacing="md">
      <Paper withBorder p="md" radius="md" bg="dark.9">
        <Group justify="space-between" pb={20}>
          <Text size="xs" c="dark.4" fw={600} style={{ textTransform: "uppercase", letterSpacing: "0.05em" }}>
            Total Requests
          </Text>
          <Activity size={16} color="var(--mantine-color-dark-4)" />
        </Group>
        <Text size="xl" fw={700} c="dark.0">
          —
        </Text>
        <Text size="xs" c="dark.5" mt={4}>
          metric to confirm
        </Text>
      </Paper>

      <Paper withBorder p="md" radius="md" bg="dark.9">
        <Group justify="space-between" pb={20}>
          <Text size="xs" c="dark.4" fw={600} style={{ textTransform: "uppercase", letterSpacing: "0.05em" }}>
            Active Users
          </Text>
          <Users size={16} color="var(--mantine-color-dark-4)" />
        </Group>
        <Text size="xl" fw={700} c="dark.0">
          —
        </Text>
        <Text size="xs" c="dark.5" mt={4}>
          metric to confirm
        </Text>
      </Paper>

      <Paper withBorder p="md" radius="md" bg="dark.9">
        <Group justify="space-between" pb={20}>
          <Text size="xs" c="dark.4" fw={600} style={{ textTransform: "uppercase", letterSpacing: "0.05em" }}>
            Service Health
          </Text>
          <Database size={16} color="var(--mantine-color-dark-4)" />
        </Group>
        <Text size="xl" fw={700} c="dark.0">
          All Systems Normal
        </Text>
        <Text size="xs" c="dark.5" mt={4}>
          as of a few seconds ago
        </Text>
      </Paper>
    </SimpleGrid>
  );
}

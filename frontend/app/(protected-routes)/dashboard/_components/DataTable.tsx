"use client";

import { Table, Badge, Paper, Box } from "@mantine/core";

const elements = [
  { service: "Auth Service", endpoint: "/api/v1/auth/login", status: "200 OK", time: "Just now", color: "teal.8" },
  { service: "User Service", endpoint: "/api/v1/users/me", status: "200 OK", time: "2 mins ago", color: "teal.8" },
  { service: "Blast Service", endpoint: "/api/v1/blast/send", status: "Pending", time: "1 hour ago", color: "dark.4" },
];

export default function DataTable() {
  const rows = elements.map((element) => (
    <Table.Tr key={element.endpoint + element.time} style={{ borderBottomColor: "var(--mantine-color-dark-8)" }}>
      <Table.Td c="dark.0" fw={500}>{element.service}</Table.Td>
      <Table.Td c="dark.4" style={{ fontFamily: "var(--font-geist-mono), monospace", fontSize: "12px" }}>{element.endpoint}</Table.Td>
      <Table.Td>
        <Badge color={element.color} variant="outline" size="sm" radius="sm" style={{ backgroundColor: "rgba(255,255,255,0.05)" }}>
          {element.status}
        </Badge>
      </Table.Td>
      <Table.Td c="dark.5" fs="sm">{element.time}</Table.Td>
    </Table.Tr>
  ));

  return (
    <Paper withBorder radius="md" bg="dark.9" style={{ overflowX: "auto", boxShadow: "none" }}>
      <Box style={{ minWidth: 600 }}>
        <Table horizontalSpacing="md" verticalSpacing="sm">
          <Table.Thead bg="dark.8">
            <Table.Tr style={{ borderBottomColor: "var(--mantine-color-dark-8)" }}>
              <Table.Th c="dark.4" fw={600} style={{ textTransform: "uppercase", fontSize: "11px", letterSpacing: "0.05em" }}>Service</Table.Th>
              <Table.Th c="dark.4" fw={600} style={{ textTransform: "uppercase", fontSize: "11px", letterSpacing: "0.05em" }}>Endpoint</Table.Th>
              <Table.Th c="dark.4" fw={600} style={{ textTransform: "uppercase", fontSize: "11px", letterSpacing: "0.05em" }}>Status</Table.Th>
              <Table.Th c="dark.4" fw={600} style={{ textTransform: "uppercase", fontSize: "11px", letterSpacing: "0.05em" }}>Time</Table.Th>
            </Table.Tr>
          </Table.Thead>
          <Table.Tbody>{rows}</Table.Tbody>
        </Table>
      </Box>
    </Paper>
  );
}

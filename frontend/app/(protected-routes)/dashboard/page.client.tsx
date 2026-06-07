"use client";

import { Box, Title, Text, Container } from "@mantine/core";
import { motion } from "framer-motion";
import StatCards from "./_components/StatCards";
import DataTable from "./_components/DataTable";

export default function DashboardPageClient({ userEmail }: { userEmail: string }) {
  const username = userEmail.split("@")[0] || "User";

  return (
    <Container size="xl" p={0}>
      <Box mb={40}>
        <motion.div
          initial={{ opacity: 0, y: -10 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.4 }}
        >
          <Title order={1} size="h2" c="dark.0" fw={700} style={{ letterSpacing: "-0.025em" }}>
            Welcome back, {username}
          </Title>
          <Text size="sm" c="dark.4" mt={4}>
            Here is the overview of your microservices network.
          </Text>
        </motion.div>
      </Box>

      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        transition={{ duration: 0.5, delay: 0.1 }}
      >
        <StatCards />
      </motion.div>

      <Box mt={40}>
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.5, delay: 0.2 }}
        >
          <Title order={2} size="h4" c="dark.0" fw={600} mb="md">
            Recent Invocations
          </Title>
          <DataTable />
        </motion.div>
      </Box>
    </Container>
  );
}

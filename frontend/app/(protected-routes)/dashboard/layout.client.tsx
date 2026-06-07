"use client";

import { AppShell, Burger, Group, NavLink, Button, Box, Text } from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { Blocks, LayoutDashboard, Settings, LogOut } from "lucide-react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { logoutAction } from "@/app/(public-routes)/auth/lib/actions";

export default function DashboardLayoutClient({ children }: { children: React.ReactNode }) {
  const [opened, { toggle }] = useDisclosure();
  const pathname = usePathname();

  return (
    <AppShell
      header={{ height: 60 }}
      navbar={{
        width: 280,
        breakpoint: "sm",
        collapsed: { mobile: !opened },
      }}
      padding="md"
      bg="dark.9"
    >
      <AppShell.Header bg="dark.9" style={{ borderBottomColor: "var(--mantine-color-dark-8)" }}>
        <Group h="100%" px="md" justify="space-between">
          <Group>
            <Burger opened={opened} onClick={toggle} hiddenFrom="sm" size="sm" color="var(--mantine-color-dark-0)" />
            <Blocks size={20} color="var(--mantine-color-dark-0)" />
            <Text fw={600} size="sm" c="dark.0" style={{ letterSpacing: "-0.025em" }}>
              mono-grpc
            </Text>
          </Group>
        </Group>
      </AppShell.Header>

      <AppShell.Navbar p="md" bg="dark.8" style={{ borderRightColor: "var(--mantine-color-dark-8)", display: "flex", flexDirection: "column" }}>
        <Box style={{ flex: 1 }}>
          <NavLink
            component={Link}
            href="/dashboard"
            label="Overview"
            leftSection={<LayoutDashboard size={16} />}
            active={pathname === "/dashboard"}
            style={{ borderRadius: "6px", marginBottom: "4px" }}
            color="dark.0"
            variant="filled"
          />
          <NavLink
            component={Link}
            href="/dashboard/settings"
            label="Settings"
            leftSection={<Settings size={16} />}
            active={pathname === "/dashboard/settings"}
            style={{ borderRadius: "6px" }}
            color="dark.0"
            variant="filled"
          />
        </Box>
        
        <Box pt="md" style={{ borderTop: "1px solid var(--mantine-color-dark-8)" }}>
          <Button
            fullWidth
            variant="subtle"
            color="dark.4"
            leftSection={<LogOut size={16} />}
            onClick={() => logoutAction()}
            justify="flex-start"
            style={{ fontWeight: 500 }}
            styles={{
              root: { '&:hover': { backgroundColor: "var(--mantine-color-dark-7)", color: "var(--mantine-color-dark-0)" } }
            }}
          >
            Sign out
          </Button>
        </Box>
      </AppShell.Navbar>

      <AppShell.Main bg="dark.9">
        {children}
      </AppShell.Main>
    </AppShell>
  );
}

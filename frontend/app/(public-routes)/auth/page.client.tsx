"use client";

import React, { useActionState, useEffect, useState } from "react";
import { loginAction, verifyOtpAction, resendOtpAction } from "./lib/actions";
import { useRouter } from "next/navigation";
import { isRedirectError } from "next/dist/client/components/redirect-error";
import { Container, Paper, Title, Text, TextInput, PasswordInput, Button, Anchor, Stack, Flex, PinInput, Group } from "@mantine/core";
import { motion, AnimatePresence } from "framer-motion";

export default function AuthPageClient() {
  const router = useRouter();
  const [state, formAction, isPending] = useActionState(loginAction, null);
  
  const [view, setView] = useState<"login" | "register" | "verify">("login");
  const [authData, setAuthData] = useState({ email: "", password: "" });
  
  const [isVerifyPending, setIsVerifyPending] = useState(false);
  const [verifyError, setVerifyError] = useState("");
  const [otp, setOtp] = useState("");

  useEffect(() => {
    if (state?.success) {
      router.push("/dashboard");
    } else if (state?.requireVerification) {
      setView("verify");
    }
  }, [state, router]);

  const handleAuthSubmit = (formData: FormData) => {
    setAuthData({
      email: formData.get("email") as string,
      password: formData.get("password") as string,
    });
    formAction(formData);
  };

  const handleVerify = async () => {
    if (otp.length !== 6) {
      setVerifyError("Silakan masukkan 6 digit OTP");
      return;
    }
    
    setIsVerifyPending(true);
    setVerifyError("");
    
    const res = await verifyOtpAction(authData.email, otp);
    if (res.error) {
      setVerifyError(res.error);
      setIsVerifyPending(false);
    } else {
      try {
        const fd = new FormData();
        fd.append("actionType", "login");
        fd.append("email", authData.email);
        fd.append("password", authData.password);
        
        const loginRes = await loginAction(null, fd);
        
        if (loginRes?.error) {
          setVerifyError("Verifikasi berhasil, namun gagal masuk otomatis. Silakan masuk manual.");
          setIsVerifyPending(false);
        } else if (loginRes?.success) {
          router.push("/dashboard");
        }
      } catch (err) {
        if (isRedirectError(err)) {
          throw err;
        }
        setVerifyError("Gagal melakukan sesi masuk otomatis.");
        setIsVerifyPending(false);
      }
    }
  };

  const handleResend = async () => {
    setVerifyError("");
    const res = await resendOtpAction(authData.email);
    if (res.error) {
      setVerifyError(res.error);
    } else {
      setVerifyError("OTP telah dikirim ulang ke email Anda.");
    }
  };

  return (
    <Flex align="center" justify="center" style={{ minHeight: "100vh", backgroundColor: "var(--mantine-color-dark-9)" }}>
      <Container size={420} w="100%" my={40}>
        <AnimatePresence mode="wait">
          {view === "verify" ? (
            <motion.div
              key="verify"
              initial={{ opacity: 0, x: 20 }}
              animate={{ opacity: 1, x: 0 }}
              exit={{ opacity: 0, x: -20 }}
              transition={{ duration: 0.3 }}
            >
              <Title ta="center" order={1} mb="xs" c="dark.0" fw={700} style={{ letterSpacing: "-0.025em" }}>
                Verify Your Email
              </Title>
              <Text c="dark.4" size="sm" ta="center" mb={32}>
                We've sent a 6-digit code to <br/>
                <Text component="span" fw={600} c="dark.0">{authData.email}</Text>
              </Text>

              <Paper withBorder shadow="md" p={30} mt={30} radius="md" bg="dark.9">
                <Stack gap="md" align="center">
                  <PinInput
                    length={6}
                    value={otp}
                    onChange={setOtp}
                    disabled={isVerifyPending}
                    type="number"
                    size="md"
                    styles={{
                      root: { justifyContent: "center" },
                      input: { 
                        backgroundColor: "var(--mantine-color-dark-8)", 
                        borderColor: "var(--mantine-color-dark-8)", 
                        color: "var(--mantine-color-dark-0)",
                        textAlign: "center"
                      }
                    }}
                  />

                  {verifyError && (
                    <Text c={verifyError.includes("telah dikirim") ? "teal.5" : "red.5"} size="sm" mt="xs" p="xs" bg={verifyError.includes("telah dikirim") ? "rgba(18, 184, 134, 0.1)" : "rgba(250, 82, 82, 0.1)"} style={{ borderRadius: "6px", width: "100%", textAlign: "center" }}>
                      {verifyError}
                    </Text>
                  )}

                  <Button
                    fullWidth
                    mt="md"
                    onClick={handleVerify}
                    loading={isVerifyPending}
                    h={40}
                    bg="dark.0"
                    c="dark.9"
                    style={{ transition: "background-color 0.2s" }}
                    onMouseEnter={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-2)")}
                    onMouseLeave={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-0)")}
                  >
                    Verify & Login
                  </Button>

                  <Group mt="md" gap="xs">
                    <Text size="sm" c="dark.4">Didn't receive the code?</Text>
                    <Anchor onClick={handleResend} size="sm" fw={700} c="blue" style={{ textDecoration: "none" }} onMouseEnter={(e) => (e.currentTarget.style.textDecoration = "underline")} onMouseLeave={(e) => (e.currentTarget.style.textDecoration = "none")}>
                      Resend OTP
                    </Anchor>
                  </Group>

                  <Anchor onClick={() => setView("login")} size="sm" c="dark.5" mt="sm">
                    Back to Sign In
                  </Anchor>
                </Stack>
              </Paper>
            </motion.div>
          ) : (
            <motion.div
              key="auth"
              initial={{ opacity: 0, x: -20 }}
              animate={{ opacity: 1, x: 0 }}
              exit={{ opacity: 0, x: 20 }}
              transition={{ duration: 0.3 }}
            >
              <Title ta="center" order={1} mb="xs" c="dark.0" fw={700} style={{ letterSpacing: "-0.025em" }}>
                {view === "register" ? "Create an Account" : "Welcome Back"}
              </Title>
              <Text c="dark.4" size="sm" ta="center" mb={32}>
                {view === "register" ? "Register for a new account" : "Sign in to your account to continue"}
              </Text>

              <Paper withBorder shadow="md" p={30} mt={30} radius="md" bg="dark.9">
                <form action={handleAuthSubmit}>
                  <input type="hidden" name="actionType" value={view === "register" ? "register" : "login"} />
                  <Stack gap="md">
                    <TextInput
                      id="email"
                      name="email"
                      label="Email Address"
                      placeholder="you@example.com"
                      required
                      disabled={isPending}
                      classNames={{ input: "custom-input" }}
                      styles={{
                        input: {
                          backgroundColor: "var(--mantine-color-dark-8)",
                          borderColor: "var(--mantine-color-dark-8)",
                          color: "var(--mantine-color-dark-0)",
                        },
                        label: { color: "var(--mantine-color-dark-4)", fontWeight: 500, marginBottom: 4 },
                      }}
                    />
                    <PasswordInput
                      id="password"
                      name="password"
                      label="Password"
                      placeholder="••••••••"
                      required
                      disabled={isPending}
                      classNames={{ input: "custom-input" }}
                      styles={{
                        input: { backgroundColor: "var(--mantine-color-dark-8)", borderColor: "var(--mantine-color-dark-8)", color: "var(--mantine-color-dark-0)" },
                        label: { color: "var(--mantine-color-dark-4)", fontWeight: 500, marginBottom: 4 },
                      }}
                    />

                    <AnimatePresence initial={false}>
                      {view === "register" && (
                        <motion.div
                          key="confirmPassword"
                          initial={{ height: 0, opacity: 0, overflow: "hidden" }}
                          animate={{ height: "auto", opacity: 1 }}
                          exit={{ height: 0, opacity: 0 }}
                          transition={{ duration: 0.3, ease: "easeInOut" }}
                        >
                          <PasswordInput
                            id="confirmPassword"
                            name="confirmPassword"
                            label="Confirm Password"
                            placeholder="••••••••"
                            required
                            disabled={isPending}
                            classNames={{ input: "custom-input" }}
                            styles={{
                              input: { backgroundColor: "var(--mantine-color-dark-8)", borderColor: "var(--mantine-color-dark-8)", color: "var(--mantine-color-dark-0)" },
                              label: { color: "var(--mantine-color-dark-4)", fontWeight: 500, marginBottom: 4 },
                            }}
                          />
                        </motion.div>
                      )}
                    </AnimatePresence>

                    {state?.error && (
                      <Text c="red.5" size="sm" mt="xs" p="xs" bg="rgba(250, 82, 82, 0.1)" style={{ borderRadius: "6px", border: "1px solid rgba(250, 82, 82, 0.2)" }}>
                        {state.error}
                      </Text>
                    )}

                    <Button
                      type="submit"
                      fullWidth
                      mt="xl"
                      loading={isPending}
                      h={40}
                      bg="dark.0"
                      c="dark.9"
                      style={{ transition: "background-color 0.2s" }}
                      onMouseEnter={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-2)")}
                      onMouseLeave={(e) => (e.currentTarget.style.backgroundColor = "var(--mantine-color-dark-0)")}
                    >
                      {view === "register" ? "Sign up" : "Sign in"}
                    </Button>
                  </Stack>
                </form>
              </Paper>

              <Text hidden={view === "register"} ta="center" mt="md" size="sm" c="dark.4">
                Don't have an account?{" "}
                <Anchor onClick={() => setView("register")} fw={700} c="blue" style={{ textDecoration: "none" }} onMouseEnter={(e) => (e.currentTarget.style.textDecoration = "underline")} onMouseLeave={(e) => (e.currentTarget.style.textDecoration = "none")}>
                  Sign up
                </Anchor>
              </Text>

              <Text hidden={view !== "register"} ta="center" mt="md" size="sm" c="dark.4">
                Already have an account?{" "}
                <Anchor onClick={() => setView("login")} fw={700} c="blue" style={{ textDecoration: "none" }} onMouseEnter={(e) => (e.currentTarget.style.textDecoration = "underline")} onMouseLeave={(e) => (e.currentTarget.style.textDecoration = "none")}>
                  Sign in
                </Anchor>
              </Text>
            </motion.div>
          )}
        </AnimatePresence>
      </Container>
    </Flex>
  );
}

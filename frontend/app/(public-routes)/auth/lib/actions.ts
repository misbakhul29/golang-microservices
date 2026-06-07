"use server";

import { signIn } from "@/lib/auth";
import { AuthError } from "next-auth";

export async function loginAction(prevState: any, formData: FormData) {
  const actionType = formData.get("actionType");
  const email = formData.get("email") as string;
  const password = formData.get("password") as string;

  if (actionType === "register") {
    const confirmPassword = formData.get("confirmPassword") as string;
    if (password !== confirmPassword) {
      return { error: "Password konfirmasi tidak cocok" };
    }

    try {
      const backendUrl = process.env.BACKEND_URL || "http://localhost:8000";
      const res = await fetch(`${backendUrl}/api/v1/auth/register`, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email, password }),
      });

      const data = await res.json();
      if (!res.ok) {
        return { error: data.message || "Gagal melakukan registrasi" };
      }

      // Instead of auto sign-in, mandate OTP verification
      return { requireVerification: true };
    } catch (error) {
      return { error: "Terjadi kesalahan koneksi ke server" };
    }
  }

  try {
    // Gunakan Object.fromEntries agar dapat menyisipkan redirectTo
    const credentials = Object.fromEntries(formData.entries());
    await signIn("credentials", {
      ...credentials,
      redirectTo: "/dashboard",
    });
    return { success: true };
  } catch (error: any) {
    if (error instanceof AuthError) {
      const err = error as any;
      const customMessage = err.code && err.code !== "CredentialsSignin" 
        ? err.code 
        : (error.cause?.err as any)?.message || "Email atau password salah";
      
      // If the backend says the account is not active, trigger OTP verification
      if (customMessage.includes("account is not active") || customMessage.includes("not active")) {
        return { requireVerification: true };
      }

      return { error: customMessage };
    }
    throw error;
  }
}

export async function verifyOtpAction(email: string, code: string) {
  try {
    const backendUrl = process.env.BACKEND_URL || "http://localhost:8000";
    const res = await fetch(`${backendUrl}/api/v1/auth/verification/verify`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ identifier: email, type: "email_verify", code }),
    });

    const data = await res.json();
    if (!res.ok) {
      return { error: data.message || "Kode verifikasi tidak valid" };
    }

    return { success: true, verification_token: data.verification_token };
  } catch (error) {
    return { error: "Gagal memverifikasi OTP" };
  }
}

export async function resendOtpAction(email: string) {
  try {
    const backendUrl = process.env.BACKEND_URL || "http://localhost:8000";
    const res = await fetch(`${backendUrl}/api/v1/auth/verification/send`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ identifier: email, type: "email_verify" }),
    });

    const data = await res.json();
    if (!res.ok) {
      return { error: data.message || "Gagal mengirim ulang OTP" };
    }

    return { success: true };
  } catch (error) {
    return { error: "Terjadi kesalahan pada server" };
  }
}

export async function logoutAction() {
  const { signOut } = await import("@/lib/auth");
  await signOut({ redirectTo: "/" });
}

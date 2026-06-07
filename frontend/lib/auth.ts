import NextAuth, { CredentialsSignin } from "next-auth";
import CredentialsProvider from "next-auth/providers/credentials";

class CustomAuthError extends CredentialsSignin {
  code: string;
  constructor(message: string) {
    super(message);
    this.code = message;
  }
}

export const { handlers, signIn, signOut, auth } = NextAuth({
  providers: [
    CredentialsProvider({
      name: "Credentials",
      credentials: {
        email: { label: "Email", type: "email" },
        password: { label: "Password", type: "password" },
      },
      async authorize(credentials) {
        if (!credentials?.email || !credentials?.password) {
          throw new CustomAuthError("Email dan password wajib diisi");
        }

        try {
          const backendUrl = process.env.BACKEND_URL || "http://localhost:8000";
          const res = await fetch(`${backendUrl}/api/v1/auth/login`, {
            method: "POST",
            headers: {
              "Content-Type": "application/json",
            },
            body: JSON.stringify({
              email: credentials.email,
              password: credentials.password,
            }),
          });

          const data = await res.json();

          if (!res.ok) {
            throw new CustomAuthError(data.message || "Gagal melakukan login");
          }

          // Return user object mixed with tokens
          return {
            id: credentials.email as string, // Using email as temporary id
            email: credentials.email as string,
            access_token: data.access_token,
            refresh_token: data.refresh_token,
            session_id: data.session_id,
          };
        } catch (error: any) {
          if (error instanceof CustomAuthError) {
            throw error;
          }
          throw new CustomAuthError("Terjadi kesalahan saat menghubungi server");
        }
      },
    }),
  ],
  callbacks: {
    async jwt({ token, user }) {
      if (user) {
        token.access_token = (user as any).access_token;
        token.refresh_token = (user as any).refresh_token;
        token.session_id = (user as any).session_id;
      }
      return token;
    },
    async session({ session, token }) {
      (session as any).access_token = token.access_token;
      (session as any).refresh_token = token.refresh_token;
      (session as any).session_id = token.session_id;
      return session;
    },
  },
  session: {
    strategy: "jwt",
  },
  pages: {
    signIn: "/auth",
  },
});

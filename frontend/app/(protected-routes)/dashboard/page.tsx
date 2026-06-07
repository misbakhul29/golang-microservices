/* Hallmark · pre-emit critique: P5 H5 E5 S4 R5 V5 */
import { auth } from "@/lib/auth";
import { redirect } from "next/navigation";
import DashboardPageClient from "./page.client";

export default async function DashboardPage() {
  const session = await auth();

  if (!session?.user) {
    redirect("/auth");
  }

  return <DashboardPageClient userEmail={session.user.email || ""} />;
}

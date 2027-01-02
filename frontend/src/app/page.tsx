import Link from "next/link";

export default function HomePage() {
  return (
    <main>
      <h1>Study App</h1>

      <p>Go + Gin + Next.jsの学習アプリです。</p>

      <Link href="/todos">
        TODO一覧を見る
      </Link>
    </main>
  );
}
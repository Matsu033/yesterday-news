type CompletionScreenProps = {
  totalCount: number;
  firstNewsId: number;
};

export default function CompletionScreen({
  totalCount,
  firstNewsId,
}: CompletionScreenProps) {
  return (
    <section className="mx-auto flex min-h-dvh max-w-md snap-start snap-always flex-col items-center justify-center bg-gray-950 px-8 text-center text-white">
      <div className="flex h-20 w-20 items-center justify-center rounded-full bg-white text-3xl text-gray-950">
        ✓
      </div>

      <p className="mt-8 text-sm font-bold tracking-[0.2em] text-gray-400">
        YESTERDAY NEWS
      </p>

      <h2 className="mt-4 text-3xl font-bold leading-relaxed">
        昨日のニュースは
        <br />
        以上です
      </h2>

      <p className="mt-5 leading-8 text-gray-400">
        {totalCount}件のニュースを読み終えました。
        <br />
        また明日のニュースを確認しましょう。
      </p>

      <a
        href={`#news-${firstNewsId}`}
        className="mt-10 rounded-xl bg-white px-8 py-3 font-bold text-gray-950 transition hover:bg-gray-200"
      >
        最初の記事に戻る
      </a>
    </section>
  );
}
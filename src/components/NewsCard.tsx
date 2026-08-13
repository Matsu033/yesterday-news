import type { News } from "@/types/news";

type NewsCardProps = {
  news: News;
  currentIndex: number;
  totalCount: number;
};

export default function NewsCard({
  news,
  currentIndex,
  totalCount,
}: NewsCardProps) {
  return (
    <section className="relative flex h-dvh snap-start flex-col justify-end overflow-hidden bg-gray-900 text-white">
      <div className="absolute inset-0">
        {news.imageUrl ? (
          <img
            src={news.imageUrl}
            alt={news.title}
            className="h-full w-full object-cover opacity-50"
          />
        ) : (
          <div className="h-full w-full bg-gradient-to-b from-gray-700 to-gray-950" />
        )}
      </div>

      <div className="relative z-10 p-6">
        <div className="mb-3 flex items-center justify-between text-sm">
          <span className="rounded-full bg-white/20 px-3 py-1">
            {news.category}
          </span>

          <span>
            {currentIndex} / {totalCount}
          </span>
        </div>

        <h2 className="mb-4 text-3xl font-bold">{news.title}</h2>

        <p className="mb-4 text-base leading-relaxed text-gray-200">
          {news.summary}
        </p>

        <div className="flex items-center justify-between text-sm text-gray-300">
          <span>{news.source}</span>

          <time dateTime={news.publishedAt}>
            {new Date(news.publishedAt).toLocaleDateString("ja-JP")}
          </time>
        </div>

        {news.articleUrl && (
          <a
            href={news.articleUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="mt-5 inline-block rounded-full bg-white px-5 py-2 font-semibold text-gray-950"
          >
            記事を読む
          </a>
        )}
      </div>
    </section>
  );
}
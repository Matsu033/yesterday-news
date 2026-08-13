import type { News } from "@/types/news";

export const newsList: News[] = [
  {
    id: 1,
    category: "国内",
    title: "ここに国内ニュースのタイトルが入ります",
    summary:
      "ここには国内ニュースの要約が入ります。重要な内容を短い文章で確認できるようにします。後からGoで作るAPIから取得したニュースデータに置き換える予定です。",
    source: "サンプルニュース",
    publishedAt: "2026年7月12日",
    imageUrl:
      "https://images.unsplash.com/photo-1495020689067-958852a7765e?auto=format&fit=crop&w=1200&q=80",
    articleUrl: "https://example.com/news/1",
  },
  {
    id: 2,
    category: "経済",
    title: "ここに経済ニュースのタイトルが入ります",
    summary:
      "企業や景気、物価などに関するニュースの要約を表示します。難しい内容でも、短い時間で概要を理解できる文章を目指します。",
    source: "サンプル経済新聞",
    publishedAt: "2026年7月12日",
    imageUrl:
      "https://images.unsplash.com/photo-1526304640581-d334cdbbf45e?auto=format&fit=crop&w=1200&q=80",
    articleUrl: "https://example.com/news/2",
  },
  {
    id: 3,
    category: "テクノロジー",
    title: "ここにテクノロジーニュースのタイトルが入ります",
    summary:
      "新しいサービスや技術に関するニュースを表示します。今後は記事のURLや画像、公開日時などをバックエンドから取得します。",
    source: "サンプルテックニュース",
    publishedAt: "2026年7月12日",
    imageUrl:
      "https://images.unsplash.com/photo-1518770660439-4636190af475?auto=format&fit=crop&w=1200&q=80",
    articleUrl: "https://example.com/news/3",
  },
];
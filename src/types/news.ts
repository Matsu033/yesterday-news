export type News = {
  id: number;
  title: string;
  summary: string;
  category: string;
  source: string;
  publishedAt: string;
  imageUrl: string;
  articleUrl: string;
};

export type NewsListResponse = {
  news: News[];
};
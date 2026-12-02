import { GetStartedClient } from './get-started-client';

export default async function GetStartedPage({
  searchParams,
}: {
  searchParams: Promise<{ path?: string }>;
}) {
  const { path } = await searchParams;

  return (
    <section className="px-4 py-10 sm:px-6 sm:py-14">
      <GetStartedClient initialPath={path} />
    </section>
  );
}

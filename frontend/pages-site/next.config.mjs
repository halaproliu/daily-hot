// configure-pages returns an empty base path for root sites and custom domains.
const basePath = process.env.PAGES_BASE_PATH ?? "/daily-hot";

export default { output: "export", basePath, trailingSlash: true };

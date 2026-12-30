# Adding a post

Publish it on Substack. It shows up at `/blog/<its Substack address>` within half an hour, with its pictures and code, and search engines still see Substack as the original.

For a post that lives only here, add a file:

1. Make a Markdown file in this folder named `YYYY-MM-DD-the-address.md`, like `2027-01-04-why-i-built-loggit.md`. The date is the one shown on the post, and the rest becomes the address: `/blog/why-i-built-loggit`.
2. Put the title on the first line as `# Why I built Loggit`, then write the post under it.
3. Push to `main`. Railway puts it live.

The blog list shows the newest post first, with the opening paragraph as its summary. `##` and `###` headings become the contents list next to the post.

- **Drafts:** start the filename with an underscore (`_an-idea.md`) and it stays off the site.
- **Pictures:** save them in `static/blog/` and use `![What it shows](/static/blog/picture.jpg)`.
- **Code, tables, quotes and task lists** work as they do on GitHub.

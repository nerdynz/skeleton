# skeleton

## Dev dependencies

The dev workflow (see `Taskfile.yml`) shells out to a few globally installed
CLI tools rather than vendoring them as project dependencies:

- [`templ`](https://templ.guide) - generates `_templ.go` from `.templ` sources.
- [`air`](https://github.com/air-verse/air) - rebuilds and restarts the server on file change.
- [`sass`](https://sass-lang.com) (dart-sass) - compiles `assets/scss/app.scss` to CSS.
- [`svg-sprite`](https://github.com/svg-sprite/svg-sprite) - packs icons under `assets/svg` into a single SVG symbol sprite (see below). Install with:

  ```sh
  npm install -g svg-sprite
  ```

  This is the only place `npm`/`node` show up in this project, and only as a
  one-off global CLI install - there's no `package.json` or `node_modules`
  here. Everything else that started life as an npm package (Pico CSS,
  htmx) is vendored into `assets/` as plain files instead of pulled in at
  build or run time.

## SVG sprites

`task svg:sprite` walks `assets/svg/**/*.svg` and, via `svg-sprite`'s symbol
mode, packs them into a single sprite file at `assets/css/sprite.svg`: one
`<symbol viewBox="...">` per icon, served as a static asset (no Sass
involved). Because each icon keeps its own `viewBox`, it scales to whatever
size the referencing `<svg>` is given - unlike a CSS background-position
sprite, which only resizes an empty box and leaves the background image
pinned at its native size.

Each symbol's id is the icon's path relative to `assets/svg`, with slashes
turned into dashes, e.g. `assets/svg/icons/home.svg` becomes `icons-home`,
referenced via `<svg><use></use></svg>` (see `views/icon.templ` and its
`Icon` component):

```html
<svg class="icon" style="width:32px;height:32px">
	<use href="/assets/css/sprite.svg#icons-home"></use>
</svg>
```

`task svg:watch` (part of the `default` dev loop) reruns this automatically
whenever a file under `assets/svg` changes.

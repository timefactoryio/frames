# Frame HTML

The browser is the runtime. This package prepares frames for Pathless's shared
presentation and interaction layer.

Go builders begin with `zero.Frame` to load embedded HTML, set dot-prefixed
template values, then call `pathless.Frames(frame)` to render and register it
before returning `nil`. No registration helper or runtime template files are
required.

`Home`, `Text`, `Slides`, and `Keyboard` return only `error`. Handle errors before
starting servers; retrieve registered frames separately with `pathless.Frames()`.
`Keyboard` sets `tag` to `panel`; the other builders retain the default `frame`.

Templates use `{{.heading}}` for `.heading` metadata. Pathless's `text/template`
inserts trusted values verbatim, then removes dot-prefixed metadata. `name`,
`type`, and `tag` remain. JavaScript values must be encoded explicitly, as
`Slides` does with `strconv.Quote`.

Frame and panel templates are HTML fragments with this order:

```html
<div class="example">
	<!-- All visible content belongs inside this container. -->
</div>

<style>
	.example { display: flex; }
</style>

<script>
	{
		const { el, state } = pathless.frame();
	}
</script>
```

- The first top-level element must be the frame's single `div` container.
- Styles and scripts are optional siblings after the container, with scripts last.
- Scope CSS selectors to the container's class; styles are not automatically isolated.
- Do not include document wrappers (`html`, `head`, or `body`).
- During insertion, `pathless.frame()` returns `{ space, el, state }`: the owning space, container, and persistent state map. Capture this context before asynchronous work.
- Use `pathless.click`, `pathless.x`, and `pathless.y` for shared interaction. Custom event listeners and observers remain the frame's responsibility.
- `pathless.layout` is a `[current, previous]` array. Use `one`, `two`, and `three` to change it; observe the universe's `class` attribute for layout changes.
- `pathless.source(name)` returns raw collection entries. Pass `true` as the second argument when consuming Blob URLs through `entry.url`. Frames can also fetch external APIs directly.
- Navigation replaces the container. Retain state in the supplied per-space, per-frame `Map`, not in references to old elements.

This contract lets the runtime use the space's `firstElementChild` directly, without selector lookup or reference invalidation. Leading whitespace and comments do not affect it.
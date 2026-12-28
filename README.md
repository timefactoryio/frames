# Frame HTML

The browser is the runtime. This package prepares frames for Pathless's shared
presentation and interaction layer.

Each template lives in its own Go subpackage with its HTML and builder, grouped
under `frame/` or `panel/`:

```text
frames.go                  Server-bound template catalog
frame/
  home/                    home.go, home.html
  text/                    text.go, text.html
  slides/                  slides.go, slides.html
panel/
  keyboard/                keyboard.go, keyboard.html
cmd/main.go                Example executable
```

Bind the catalog once with `catalog := frames.New(server)`, then call `Home`,
`Text`, `Slides`, and `Keyboard` in navigation order. The `Frames` interface
documents each method. Call `server.Start()` after registration.

You can also import the components you want directly:
`home.Register(server, logo, heading)`, `text.Register(server, path)`, and
`slides.Register(server, source)`. Each prepares its inputs, renders its embedded
template, and registers the finished HTML with `server.Frame`. Slides also
publishes the deck under its collection name. Pass a local directory or a URL
serving bytes from `Save` with `Content-Type: application/timefactory.fx`.
Any input or rendering failure is logged and exits the process before the
server starts. The static
`keyboard.Register(server)` passes its embedded HTML
directly to `server.Panel`. See [`cmd/main.go`](cmd/main.go) for a complete
example. Provide only trusted sources for inline SVG and Markdown.

Run the local demo with `cd cmd && go run .`. It publishes `./slides` at
`/slides` and writes `./slides.bin` for upload. To containerize
your own app, use the [Docker example in the FX README](https://github.com/timefactoryio/fx#docker).

For frames specific to your own Go package, use FX directly: load or publish
assets as needed, render template data if needed, and pass the finished
fragment to `server.Frame(html)` or `server.Panel(html)`. Static frames can
pass embedded HTML directly. FX stores the fragments unchanged.

## Frame fragments

- The first top-level element must be the frame's single `div` container.
- Styles and scripts are optional siblings after the container, with scripts last.
- Scope CSS selectors to the container's class; styles are not automatically isolated.
- Do not include document wrappers (`html`, `head`, or `body`).
- During insertion, `pathless.frame()` returns `{ space, el, state }`: the owning space, container, and persistent state map. Capture this context before asynchronous work.
- Use `pathless.click`, `pathless.x`, and `pathless.y` for shared interaction. Custom event listeners and observers remain the frame's responsibility.
- Use `pathless.layout(index)` to switch or cycle layouts (`0`, `1`, or `2`). Observe the universe's `class` attribute for layout and variant changes.
- `pathless.source(name)` returns raw collection entries. Pass `true` as the second argument when consuming Blob URLs through `entry.url`. Frames can also fetch external APIs directly.
- Navigation replaces the container. Retain state in the supplied per-space, per-frame `Map`, not in references to old elements.

This contract lets the runtime use the space's `firstElementChild` directly, without selector lookup or reference invalidation. Leading whitespace and comments do not affect it.

## Example: a counter frame

Save either version as `counter.html`, embed it as a Go string with
`//go:embed counter.html`, and pass it to `server.Frame(counterHTML)`.
Both versions restore the count when Pathless remounts the frame.

### Without a JavaScript class

Use a scoped block when the frame only needs a small amount of setup and event handling.

```html
<div class="counter">
	<button type="button"></button>
</div>

<style>
	.counter { display: flex; justify-content: center; }
</style>

<script>
	{
		const { el, state } = pathless.frame();
		const button = el.querySelector("button");
		let count = state.get("count") ?? 0;
		const render = () => { button.textContent = `Count: ${count}`; };

		pathless.click(button, () => {
			state.set("count", ++count);
			render();
		});
		render();
	}
</script>
```

### With a JavaScript class

Use a class when named methods make the frame's behavior easier to follow.
Create a new instance on each mount; keep anything that should survive navigation
in Pathless's `state` map, not just on the instance.

```html
<div class="counter">
	<button type="button"></button>
</div>

<style>
	.counter { display: flex; justify-content: center; }
</style>

<script>
	{
		class Counter {
			constructor({ el, state }) {
				this.button = el.querySelector("button");
				this.state = state;
				this.count = state.get("count") ?? 0;
				pathless.click(this.button, () => this.increment());
				this.render();
			}

			increment() {
				this.state.set("count", ++this.count);
				this.render();
			}

			render() {
				this.button.textContent = `Count: ${this.count}`;
			}
		}

		new Counter(pathless.frame());
	}
</script>
```
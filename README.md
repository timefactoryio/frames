# Frame HTML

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
		const { el, state } = pathless.frame;
	}
</script>
```

- The first top-level element must be the frame's single `div` container.
- Styles and scripts are optional siblings after the container, with scripts last.
- Scope CSS selectors to the container's class; styles are not automatically isolated.
- Do not include document wrappers (`html`, `head`, or `body`).
- During insertion, `pathless.frame` returns `{ el, state }`: the container (not the enclosing space) and persistent state map. Capture this context for later callbacks.
- Frames do not register their own event listeners or require listener cleanup. System-managed frame binding is outside the scope of the current notification changes. Read individual system fields with `pathless.get('layout')`, or use `pathless.get()` for a snapshot of all fields.
- Navigation replaces the container. Retain state in the supplied per-space, per-frame `Map`, not in references to old elements.

This contract lets the runtime use the space's `firstElementChild` directly, without selector lookup or reference invalidation. Leading whitespace and comments do not affect it.
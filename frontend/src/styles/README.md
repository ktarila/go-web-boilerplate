# styles

The look of the whole app, in one file. Change `theme.css` and everything follows.

Colours are named for what they are for, not what they are: `surface`, `line`,
`accent`, `danger`. Each has a light and a dark value. Components use only these
names, so a rebrand is an edit to the values here, plus `public/logo.svg` and
`components/layout/Brand.tsx`.

The style is flat: no shadows, no gradients, small corners. Areas are set apart by
colour. If you change a colour, run `make e2e`, which checks that all text is
still readable, in both themes.

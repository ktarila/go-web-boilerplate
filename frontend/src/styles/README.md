# styles

The appearance of the application is defined in one file, `theme.css`.

Colours are named after their purpose, such as `surface`, `line`, `accent`, and `danger`, and each has a light and a dark value. The components
use these names. Thus, the application can be rebranded by changing the values in this file, `public/logo.svg`, and
`components/layout/Brand.tsx`.

The design is flat, without shadows or gradients. Areas are separated by colour, and corners have a small radius. After a colour is changed,
`make e2e` can be used to check that the text has adequate contrast in both themes.

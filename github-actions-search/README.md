# GitHub Actions Workflow Search

A lightweight Chrome Extension that adds a search box to the GitHub Actions tab, allowing you to quickly filter and find specific workflows in repositories with many CI/CD pipelines.

## Features

- **Fuzzy Search:** Quickly find workflows even if you don't type the exact name (e.g., typing "bld" matches "Build and Deploy").
- **Native UI Integration:** Uses GitHub's native CSS classes (`Primer` styling) so it seamlessly blends in with GitHub's Light and Dark modes.
- **Dynamic Loading Support:** Works smoothly with GitHub's Turbo/PJAX navigation—no page reloads required.

## Installation

### From Chrome Web Store
*(Link to be added once published)*

### Manual Installation (Developer Mode)

1. Clone or download this repository.
2. Open Google Chrome and go to `chrome://extensions/`.
3. Enable **Developer mode** in the top right corner.
4. Click **Load unpacked** in the top left.
5. Select the `github-actions-search` directory.

## How it Works

The extension injects a `content.js` script whenever you visit a `https://github.com/*/actions*` URL. It observes the DOM for the Actions sidebar and prepends a search input field. As you type, it filters the `<a>` tags corresponding to the workflows using a simple fuzzy matching algorithm.

## License

MIT License

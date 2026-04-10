# ⬇ Gozen Desktop - Modern Linux Download Manager

A powerful desktop download manager built with Tauri 2, Vue 3, and TypeScript for Linux with Wayland support.

## 🚀 Technology Stack Comparison

| Layer | Motrix (Legacy) | **Gozen Desktop (Next)** |
|-------|----------------|--------------------------|
| Runtime | Electron | **Tauri 2 (Rust)** |
| Frontend | Vue 2 + Vuex | **Vue 3 Composition API + Pinia** |
| UI Framework | Element UI | **Naive UI** |
| Language | JavaScript | **TypeScript + Rust** |
| Styling | SCSS + Element theme | **Vanilla CSS + Custom Properties** |
| Engine Mgmt | Node.js child_process | **Tauri Sidecar** |
| Build System | electron-builder | **Vite + Cargo** |
| Bundle Size | ~80 MB | **~20 MB** |
| Auto-Update | electron-updater | **Tauri Updater Plugin** |
| Display Server | X11 | **Wayland Native** |

## ✨ New Features & Optimizations

### 🎨 Enhanced UI/UX
- **Modern Card-based Design**: Beautiful task cards with smooth animations
- **Dark/Light Theme Toggle**: Switch between themes instantly
- **Responsive Layout**: Optimized for all screen sizes
- **Custom Scrollbars**: Styled to match the theme
- **Gradient Headers**: Eye-catching purple gradient design

### 📊 Statistics Dashboard
- **Real-time Stats Cards**: Total tasks, active downloads, completed, total speed
- **Speed History Chart**: Live canvas-based speed graph
- **Animated Counters**: Smooth transitions for statistics
- **Color-coded Icons**: Gradient backgrounds for different metrics

### 🔍 Advanced Filtering & Search
- **Status Filters**: All, Active, Completed, Failed
- **Full-text Search**: Search by filename or URL
- **Bulk Actions**: Resume all, pause all, delete completed, retry failed
- **Task Counter**: Real-time count of filtered results

### 📱 Interactive Task Cards
- **Rich Task Information**: Filename, URL, progress, speed, ETA, size
- **Context Menu**: Right-click for quick actions
- **Inline Controls**: Play, pause, details, delete buttons with tooltips
- **Status Indicators**: Color-coded tags and progress bars
- **Details Modal**: Comprehensive download information popup
- **Hover Effects**: Smooth animations on interaction

### 🎯 New Download Modal
- **Smart URL Detection**: Auto-extract filename from URL on paste
- **Concurrency Slider**: Visual thread selection (1-64) with recommendations
- **Speed Limit Options**: Preset limits with emoji indicators
- **Directory Browser**: Native file picker integration
- **Advanced Options**: Auto-start, notifications, queue management
- **Form Validation**: Real-time URL format checking
- **Loading States**: Visual feedback during operations

### ⚡ Performance Improvements
- **Auto-refresh**: Tasks update every 2 seconds
- **Efficient Rendering**: Virtual scrolling ready
- **Optimized Bundle**: Tree-shaking and code splitting
- **Native Wayland**: No X11 overhead

### 🛠️ Developer Experience
- **TypeScript**: Full type safety
- **Pinia Store**: Modern state management
- **Composables**: Reusable logic with `useDownloader`
- **Component Architecture**: Modular, maintainable code
- **Hot Reload**: Fast development with Vite

## 📦 Installation

### Prerequisites
```bash
# Install Rust
curl --proto '=https' --tlsv1.2 -sSf https://sh.rustup.rs | sh

# Install Node.js (v18+)
nvm install 18

# Install system dependencies (Ubuntu/Debian)
sudo apt install libwebkit2gtk-4.1-dev \
    build-essential \
    curl \
    wget \
    libssl-dev \
    libgtk-3-dev \
    libayatana-appindicator3-dev \
    librsvg2-dev
```

### Setup
```bash
cd desktop-app
npm install
```

### Development
```bash
# Run in development mode
npm run tauri:dev

# Or just the frontend
npm run dev
```

### Production Build
```bash
# Build for production
npm run tauri:build

# Output will be in src-tauri/target/release/bundle/
```

## 🎮 Usage

### Starting a Download
1. Click **"New Download"** button
2. Paste or enter the download URL
3. Configure options (concurrency, speed limit, output directory)
4. Click **"Start Download"**

### Managing Downloads
- **Pause/Resume**: Use the play/pause buttons on each task
- **Search**: Type in the search bar to filter downloads
- **Filter**: Click status tabs to view specific download states
- **Bulk Actions**: Use the dropdown for batch operations
- **Details**: Click info icon or right-click for context menu
- **Delete**: Confirm deletion with the trash icon

### Theme Switching
Click the moon/sun icon in the header to toggle between dark and light modes.

## 🏗️ Project Structure

```
desktop-app/
├── src/
│   ├── components/
│   │   ├── DownloadTaskItem.vue    # Individual download card
│   │   ├── StatsPanel.vue          # Statistics dashboard
│   │   └── NewDownloadModal.vue    # New download dialog
│   ├── composables/
│   │   └── useDownloader.ts        # Download logic
│   ├── stores/
│   │   └── download.ts             # Pinia store
│   ├── App.vue                     # Main application
│   └── main.ts                     # Entry point
├── src-tauri/
│   ├── src/
│   │   └── main.rs                 # Rust backend
│   ├── Cargo.toml                  # Rust dependencies
│   └── tauri.conf.json             # Tauri configuration
├── package.json
└── vite.config.ts
```

## 🔧 Configuration

### Concurrency Recommendations
- **1-8 threads**: Small files, unstable connections
- **9-16 threads**: Standard downloads (recommended default)
- **17-32 threads**: Large files, fast connections
- **33-64 threads**: Maximum performance (use with caution)

### Speed Limits
- Unlimited (default)
- 500 KB/s - 100 MB/s (preset options)

## 🐛 Troubleshooting

### Wayland Issues
If you encounter display issues on Wayland:
```bash
# Set environment variable
export GDK_BACKEND=wayland
```

### Build Errors
Ensure all system dependencies are installed:
```bash
sudo apt update
sudo apt install --reinstall libwebkit2gtk-4.1-dev
```

## 📝 License

MIT License - see LICENSE file for details.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 🙏 Acknowledgments

- [Tauri](https://tauri.app/) - Desktop app framework
- [Vue 3](https://vuejs.org/) - Frontend framework
- [Naive UI](https://www.naiveui.com/) - UI component library
- [Pinia](https://pinia.vuejs.org/) - State management
- [Motrix](https://motrix.app/) - Inspiration for the original app

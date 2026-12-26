# System Size Command

Lists the size of all files and folders in the current directory, sorted by size descending.

## Usage
```bash
minhthetus-cli sys size [options]
```

## Options

*   `-h, --help`: Show the help message and exit.

## Flow

1.  **Retrieve Current Working Directory**:
    *   Finds the absolute path of the current directory.
2.  **Scan Directory Entries**:
    *   Reads all files and folders, including hidden files/directories (e.g. starting with `.`).
3.  **Calculate Disk Usage**:
    *   Shows a loading spinner animation (`Calculating disk usage using <N> workers...`) immediately.
    *   Uses **actual allocated disk blocks** (`st_blocks * 512`, matching `du`) on macOS/Linux so sparse files (e.g. Docker/VM images) do not report inflated apparent sizes; falls back to file size on Windows.
    *   **Explicitly skips symlinks** (never follows them and does not count them toward `Files` or `Total size`).
    *   **Deduplicates hardlinks** (`dev`, `ino`) on macOS/Linux so shared inodes are counted only once.
    *   For directories: Recursively walks the directory tree using a workload-balanced worker pool.
4.  **Sort Entries**:
    *   Sorts all directory entries descending by their calculated allocated disk usage.
5.  **Render Table**:
    *   Presents a clean, formatted table mapping: `SIZE`, `TYPE` (`dir`, `file`, or `link`), and `NAME`.
    *   Top-level symlinks are displayed with `TYPE: link` and `-> (symlink skipped)`.
    *   Colorizes size outputs according to disk space:
        *   **Red**: Size $\ge$ 100 MB.
        *   **Yellow**: Size $\ge$ 1 MB.
        *   **Green**: Size $<$ 1 MB.
    *   Displays the total time taken (color-coded: Green for <500ms, Yellow for <10s, Red for >=10s) and worker pool size (e.g. `⏳ Calculated in 2.3ms (using 8 workers)`).
    *   Displays a summarized statistics card (`📊 SUMMARY (allocated disk usage)`) with total files, directory count, total size, and—when present—`Symlinks skipped` and `Hardlinks deduped` counts.

## Version History

* **First Stable Version Supported**: `v1.3.4`
* **Latest Stable Version Update**: `v1.17.3`

- **v1.17.3**: Fixed inflated directory size reports on macOS/Linux by using real allocated disk blocks (`st_blocks * 512`) instead of apparent size for sparse files, explicitly skipping symlinks (`TYPE: link`), and deduplicating hardlinks by inode.
- **v1.5.2**: Added active loading spinner animation immediately when running the command, displayed the number of parallel workers used for calculation, color-coded the calculated elapsed time based on speed threshold, and printed recursive counts of files, folders, and total size.
- **v1.5.0**: Parallelized directory size calculations using a workload-balanced concurrency pool. Subdirectories at all depths are dynamically enqueued to ensure uniform worker utilization.
  - **Benchmark Data** (Tested on `/Users/lap15864-local` containing ~1.2 million directories and 150+ GB, warm filesystem cache):
    - **Single-Threaded Baseline**: `3m 12.292s` (192.29s)
    - **Parallel v1 (Static Top-Level split)**: `2m 8.197s` (128.20s) — `~1.50x` speedup
    - **Parallel v2 (Workload-Balanced)**: `1m 34.159s` (94.16s) — **`~2.04x` speedup** (more than 2x faster)
- **v1.3.4**: Introduced the directory size calculation command.

import { memo } from 'react';

function StatusBar({ tools, queue, playlistQueue = [] }) {
  const ytDlp = tools?.ytDlp;
  const ffmpeg = tools?.ffmpeg;

  let activeCount = queue.filter((q) => q.status === 'downloading').length;
  let processingCount = queue.filter((q) => q.status === 'processing').length;
  let failedCount = queue.filter((q) => q.status === 'failed').length;

  playlistQueue.forEach((pl) => {
    (pl.items || []).forEach((it) => {
      if (it.status === 'downloading') activeCount += 1;
      else if (it.status === 'processing') processingCount += 1;
      else if (it.status === 'failed') failedCount += 1;
    });
  });

  return (
    <footer className="status-bar">
      <div className="status-tools">
        <span className="status-tool-item" title={ytDlp?.path || ytDlp?.error || ''}>
          <span className={`status-dot ${ytDlp?.available ? 'ok' : 'missing'}`} />
          <span>
            yt-dlp {ytDlp?.available ? ytDlp.version : 'not found'}
          </span>
        </span>
        <span className="status-tool-item" title={ffmpeg?.path || ffmpeg?.error || ''}>
          <span className={`status-dot ${ffmpeg?.available ? 'ok' : 'missing'}`} />
          <span>
            FFmpeg {ffmpeg?.available ? ffmpeg.version : 'not found'}
          </span>
        </span>
      </div>
      <div>
        {activeCount} active · {processingCount} processing · {failedCount} failed
      </div>
    </footer>
  );
}

export default memo(StatusBar);

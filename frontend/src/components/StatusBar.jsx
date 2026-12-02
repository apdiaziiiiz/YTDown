export default function StatusBar({ tools, queue }) {
  const ytDlp = tools?.ytDlp;
  const ffmpeg = tools?.ffmpeg;

  const activeCount = queue.filter((q) => q.status === 'downloading').length;
  const processingCount = queue.filter((q) => q.status === 'processing').length;
  const failedCount = queue.filter((q) => q.status === 'failed').length;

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

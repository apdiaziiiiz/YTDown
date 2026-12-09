import { memo } from 'react';

function StageStepper({ stages = [], compact = false }) {
  const visibleStages = (stages || []).filter((s) => s.status !== 'skipped');
  if (visibleStages.length === 0) return null;

  return (
    <div className={`stage-stepper${compact ? ' compact' : ''}`} aria-label="Download stages">
      {visibleStages.map((stage, idx) => {
        const isDone = stage.status === 'completed';
        const isActive = stage.status === 'active';
        const isFailed = stage.status === 'failed';
        const showPct =
          isActive &&
          (stage.key === 'video' || stage.key === 'audio') &&
          typeof stage.progress === 'number';

        return (
          <div key={stage.key} className="stage-step-wrap">
            {idx > 0 && <span className={`stage-connector${isDone || isActive ? ' lit' : ''}`} />}
            <div className={`stage-pill ${stage.status}`} title={stage.error || stage.name}>
              <span className="stage-icon" aria-hidden="true">
                {isDone && '✓'}
                {isActive && '●'}
                {isFailed && '✕'}
                {stage.status === 'pending' && '○'}
              </span>
              <span className="stage-name">{stage.name}</span>
              {showPct && <span className="stage-pct">{Math.round(stage.progress)}%</span>}
            </div>
          </div>
        );
      })}
    </div>
  );
}

export default memo(StageStepper);

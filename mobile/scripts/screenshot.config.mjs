// Wait times in ms per screen category
export const WAIT = {
  static: 1500, // no data fetch (sign-in, new job form, new room form)
  data: 2500,   // single data fetch (jobs list, job detail, edit job)
  deep: 3000,   // multiple fetches (room detail)
};

export const SCREENS = {
  'sign-in': { url: () => 'reclaim:///sign-in', wait: WAIT.static, needsJob: false, needsRoom: false },
  'jobs': { url: () => 'reclaim:///', wait: WAIT.data, needsJob: false, needsRoom: false },
  'job-new': { url: () => 'reclaim:///jobs/new', wait: WAIT.static, needsJob: false, needsRoom: false },
  'job-detail': { url: (ids) => `reclaim:///jobs/${ids.jobId}`, wait: WAIT.data, needsJob: true, needsRoom: false },
  'job-edit': { url: (ids) => `reclaim:///jobs/${ids.jobId}/edit`, wait: WAIT.data, needsJob: true, needsRoom: false },
  'room-new': { url: (ids) => `reclaim:///jobs/${ids.jobId}/rooms/new`, wait: WAIT.static, needsJob: true, needsRoom: false },
  'edit-items-sheet': { url: (ids) => `reclaim:///jobs/${ids.jobId}/rooms/new?openModal=select-items`, wait: WAIT.static + 600, needsJob: true, needsRoom: false },
  'room-detail': { url: (ids) => `reclaim:///jobs/${ids.jobId}/rooms/${ids.roomId}`, wait: WAIT.deep, needsJob: true, needsRoom: true },
  'settings': { url: () => 'reclaim:///settings', wait: WAIT.data, needsJob: false, needsRoom: false },
};

export const FLOWS = {
  'jobs': [
    { label: '01-jobs-list', screen: 'jobs' },
    { label: '02-job-detail', screen: 'job-detail' },
    { label: '03-job-edit', screen: 'job-edit' },
  ],
  'room': [
    { label: '01-job-detail', screen: 'job-detail' },
    { label: '02-new-room', screen: 'room-new' },
    { label: '03-room-detail', screen: 'room-detail' },
  ],
};

// Handwritten normalized synthetic pages. Durations are whole seconds or unknown.
const build = ['build', 13];
const test = ['test', 17];
const untimed = ['lint', null];
const early = ['check', 7];
const late = ['check', 11];

export const forward = [[build, early, untimed], [test, late, build, early]];
export const reversed = [[late, build, early, test], [untimed, early, build]];
export const substituted = [[build, early, ['foreign', null]], [test, late, build, early]];

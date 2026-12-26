// PageHTML files for a program of anyone: open, change, write, check. It touches no file, no network and no browser.
// Few names, and all of them written in types.ts: what is behind them may change with no word to whoever uses this.
import { check as checkFile } from '../../check/src/index';
import { open as openFile } from './open';
import type { Api } from './types';
import { write as writeFile } from './write';

export type * from './types';
export { LockedError } from './open';
export { InvalidError } from './write';
export const open: Api['open'] = openFile;
export const write: Api['write'] = writeFile;
export const check: Api['check'] = checkFile;

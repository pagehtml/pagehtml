// npm test: the built package against the test suite of the standard, in ../tests, and the examples of its README.
import { join } from 'node:path';
import { runSuite } from './open';

const { bad, ran } = await runSuite(join(import.meta.dirname, '../open/dist'), join(import.meta.dirname, '../../tests/core'));
console.log(`${ran}; ${bad.length} faults`);
if (bad.length) { console.error(bad.join('\n')); process.exitCode = 1; }

const fs = require('fs');
const path = require('path');

const interpreter = require('./interpreter');

function printUsage() {
	console.error('Usage: node main.js <path-to-file.runic>');
}

function run() {
	const inputPath = process.argv[2];
	if (!inputPath) {
		printUsage();
		process.exitCode = 1;
		return;
	}

	const resolvedPath = path.resolve(inputPath);
	if (!fs.existsSync(resolvedPath)) {
		console.error(`Runic file not found: ${resolvedPath}`);
		process.exitCode = 1;
		return;
	}

	const sourceCode = fs.readFileSync(resolvedPath, 'utf-8');
	try {
		interpreter(sourceCode);
	} catch (error) {
		console.error(error.message);
		process.exitCode = 1;
	}
}

run();

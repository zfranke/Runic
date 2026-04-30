const fs = require('fs');
const path = require('path');
const PEG = require('pegjs');

const grammarPath = path.join(__dirname, 'grammar.pegjs');
const grammar = fs.readFileSync(grammarPath, 'utf8');
const parser = PEG.generate(grammar);

function parse(sourceCode) {
  try {
    return parser.parse(sourceCode);
  } catch (error) {
    const location = error.location ? ` at line ${error.location.start.line}, column ${error.location.start.column}` : '';
    throw new Error(`Parse error${location}: ${error.message}`);
  }
}

module.exports = parse;
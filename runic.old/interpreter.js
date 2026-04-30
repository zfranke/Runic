const parse = require('./parse');

function evaluateExpression(node, environment) {
  switch (node.type) {
    case 'NumberLiteral':
    case 'StringLiteral':
      return node.value;
    case 'Identifier':
      if (!(node.name in environment)) {
        throw new Error(`Undefined rune: ${node.name}`);
      }
      return environment[node.name];
    case 'BinaryExpression': {
      const left = evaluateExpression(node.left, environment);
      const right = evaluateExpression(node.right, environment);

      switch (node.operator) {
        case '+':
          return left + right;
        case '-':
          return left - right;
        case '*':
          return left * right;
        case '/':
          return left / right;
        default:
          throw new Error(`Unsupported operator: ${node.operator}`);
      }
    }
    default:
      throw new Error(`Unsupported expression node: ${node.type}`);
  }
}

function executeStatement(statement, environment, writeOutput, outputs) {
  if (statement.type === 'VariableDeclaration') {
    environment[statement.name] = evaluateExpression(statement.value, environment);
    return;
  }

  if (statement.type === 'EvokeStatement') {
    const result = evaluateExpression(statement.expression, environment);
    outputs.push(result);
    writeOutput(result);
    return;
  }

  throw new Error(`Unsupported statement node: ${statement.type}`);
}

function interpret(sourceCode, options = {}) {
  const ast = parse(sourceCode);
  const environment = Object.create(null);
  const outputs = [];
  const writeOutput = options.writeOutput || ((value) => console.log(value));

  for (const statement of ast.body) {
    executeStatement(statement, environment, writeOutput, outputs);
  }

  return {
    ast,
    environment,
    outputs
  };
}

module.exports = interpret;



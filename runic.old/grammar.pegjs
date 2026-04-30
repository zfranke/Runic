start
  = _ statements:statement* {
      return {
        type: "Program",
        body: statements
      };
    }

statement
  = stmt:(variableDeclaration / evokeStatement) _ { return stmt; }

variableDeclaration
  = "rune" __ name:identifier _ typeAnnotation:typeAnnotation? _ "=" _ expr:expression _ ";" {
      return {
        type: "VariableDeclaration",
        name,
        valueType: typeAnnotation || null,
        value: expr
      };
    }

typeAnnotation
  = ":" _ typeName:identifier { return typeName; }

evokeStatement
  = "evoke" _ "(" _ expr:expression _ ")" _ ";" {
      return {
        type: "EvokeStatement",
        expression: expr
      };
    }

expression
  = additive

additive
  = head:multiplicative tail:(_ operator:("+" / "-") _ right:multiplicative)* {
      return tail.reduce(function(acc, part) {
        return {
          type: "BinaryExpression",
          operator: part[1],
          left: acc,
          right: part[3]
        };
      }, head);
    }

multiplicative
  = head:primary tail:(_ operator:("*" / "/") _ right:primary)* {
      return tail.reduce(function(acc, part) {
        return {
          type: "BinaryExpression",
          operator: part[1],
          left: acc,
          right: part[3]
        };
      }, head);
    }

primary
  = number
  / string
  / identifierReference
  / "(" _ expr:expression _ ")" { return expr; }

identifierReference
  = name:identifier {
      return {
        type: "Identifier",
        name
      };
    }

number
  = digits:[0-9]+ {
      return {
        type: "NumberLiteral",
        value: Number(digits.join(""))
      };
    }

string
  = '"' chars:doubleQuotedCharacter* '"' {
      return {
        type: "StringLiteral",
        value: chars.join("")
      };
    }
  / "'" chars:singleQuotedCharacter* "'" {
      return {
        type: "StringLiteral",
        value: chars.join("")
      };
    }

doubleQuotedCharacter
  = "\\\\" { return "\\"; }
  / '\\"' { return '"'; }
  / !'"' c:. { return c; }

singleQuotedCharacter
  = "\\\\" { return "\\"; }
  / "\\'" { return "'"; }
  / !"'" c:. { return c; }

identifier
  = first:[a-zA-Z_] rest:[a-zA-Z0-9_]* {
      return first + rest.join("");
    }

_ "optional whitespace"
  = (whitespace / comment)*

__ "required whitespace"
  = (whitespace / comment)+

whitespace
  = [ \t\n\r]

comment
  = "//" [^\n\r]*
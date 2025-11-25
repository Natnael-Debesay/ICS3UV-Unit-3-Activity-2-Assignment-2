/**
 * @author Natnael Debesay
 * @version 1.0.0
 * @date 2025-11-24
 * @fileoverview This program converts cents into dollars.
 */

// variables
let cents;
let dollars;

// process
cents = prompt("Money in Cents: ") || 0; 

// process
dollars = cents / 100;

// output 
console.log("\n");
console.log("The amount in dollars is: " + "$" + dollars + "!");

console.log("\nDone.")

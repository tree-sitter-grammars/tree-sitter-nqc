import XCTest
import SwiftTreeSitter
import TreeSitterNQC

final class TreeSitterNQCTests: XCTestCase {
    func testCanLoadGrammar() throws {
        let parser = Parser()
        let language = Language(language: tree_sitter_nqc())
        XCTAssertNoThrow(try parser.setLanguage(language),
                         "Error loading NQC grammar")
    }
}

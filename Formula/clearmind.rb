class Clearmind < Formula
  desc "TUI flashcard app for investigation"
  homepage "https://github.com/xopo/clearmind"
  version "1.0.1"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/xopo/clearmind/releases/download/v1.0.1/clearmind-darwin-arm64"
      sha256 "5625b1a8bbccfb76f90912cf1b462f1cdd2ad03c6d4aaee92a2153925a646e0a"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/xopo/clearmind/releases/download/v1.0.1/clearmind-linux-amd64"
      sha256 "abef628bd5aff04d567fb99338c2167c8de1b52bf8659a351acb9219832b0b57"
    end
  end

  def install
    if OS.mac?
      bin.install "clearmind-darwin-arm64" => "clearmind"
    else
      bin.install "clearmind-linux-amd64" => "clearmind"
    end
  end

  test do
    assert_predicate bin/"clearmind", :exist?
  end
end

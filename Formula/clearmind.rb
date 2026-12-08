class Clearmind < Formula
  desc "TUI flashcard app for investigation"
  homepage "https://github.com/xopo/clearmind"
  version "1.0.1"
  license "MIT"

  on_macos do
    on_arm do
      url "https://github.com/xopo/clearmind/releases/download/beta/clearmind"
      sha256 "c7c193533852284b812106ffb6411d3a6b46e6b6830a91af27f78bca59f02b68"
    end
  end

  on_linux do
    on_intel do
      url "https://github.com/xopo/clearmind/releases/download/beta/clearmind-x86"
      sha256 "1538181974c958711e31863cc69f9a4bbfc61ce4d35cfa35a4d8610b2a66e1ad"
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

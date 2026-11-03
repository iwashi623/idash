import { useEffect, useRef, useState } from "react";

/** ベンチの stdout。走行中は末尾に追従する(チェックで止められる)。 */
export default function StdoutPane({ text, live }: { text: string; live: boolean }) {
  const [follow, setFollow] = useState(true);
  const pre = useRef<HTMLPreElement>(null);
  useEffect(() => {
    if (live && follow && pre.current) pre.current.scrollTop = pre.current.scrollHeight;
  }, [text, live, follow]);
  return (
    <>
      <div className="stdout-head">
        <h4>Stdout</h4>
        {live && (
          <label className="follow">
            <input type="checkbox" checked={follow} onChange={(e) => setFollow(e.target.checked)} /> 末尾を追う
          </label>
        )}
      </div>
      <pre ref={pre} className="stdout">
        {text || (live ? "(出力待ち...)" : "(出力なし)")}
      </pre>
    </>
  );
}

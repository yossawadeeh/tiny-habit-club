import { appDayOf, formatThaiDate, formatThaiTime } from "@/lib/thai-date";

/**
 * When a message was sent (PRD 7.3): "07:03 น." on the server's today,
 * else "อ. 24 พ.ย. 2569 07:03 น.". today is the server's ("YYYY-MM-DD", BR-T).
 */
export function chatTime(sentAt: string, today: string | undefined): string {
  const at = new Date(sentAt);
  const time = formatThaiTime(at);
  return today !== undefined && appDayOf(at) === today ? time : `${formatThaiDate(at)} ${time}`;
}
